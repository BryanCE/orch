package agent

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/shapes"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// base36Digits are the digits of a base-36 random identifier, in order.
const base36Digits = "0123456789abcdefghijklmnopqrstuvwxyz"

// questionIDLength is the number of random base-36 digits in one question id.
const questionIDLength = 8

// askQuestionMax is the longest question text orch_ask keeps.
const askQuestionMax = 200

// reNotifyInterval is how often a blocked orch_ask repeats its state-change notification: one minute.
const reNotifyInterval = time.Duration(units.MSPerMinute) * time.Millisecond

// isoMilliLayout formats a time the way JavaScript's toISOString does: UTC, with milliseconds.
const isoMilliLayout = "2006-01-02T15:04:05.000Z07:00"

// writingTools are the harness tools whose target file orch records as touched.
var writingTools = map[string]bool{"edit": true, "write": true, "multi_edit": true, "apply_patch": true}

type askParams struct {
	Question string `json:"question"`
}

// askTool is orch_ask: it asks the orchestrator a blocking question and waits for its answer.
type askTool struct {
	presence *AgentPresence
	daemon   types.DaemonLink
	notify   types.BridgeNotifier
}

func (tool askTool) Name() string   { return "orch_ask" }
func (tool askTool) Label() *string { label := "Ask " + policy.Term("orch"); return &label }
func (tool askTool) Description() string {
	return "Ask the " + policy.Term("orch") + " a blocking question and wait for its answer."
}
func (tool askTool) PromptSnippet() *string {
	snippet := "Ask the " + policy.Term("orch") + " a blocking decision question and wait for its answer"
	return &snippet
}
func (tool askTool) PromptGuidelines() []string {
	return []string{"Use orch_ask when blocked on a decision the " + policy.Term("orch") + " must make (ambiguous spec, missing file, risky choice) - it blocks until the " + policy.Term("orch") + " answers; do not use it for things you can verify yourself."}
}
func (askTool) Parameters() json.RawMessage {
	data, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"question": map[string]any{"type": "string", "description": "Decision question for the " + policy.Term("orch")},
		},
		"required": []string{"question"},
	})
	return data
}

// Execute asks the orchestrator and returns its answer. The question is recorded as this agent's asking state
// while it waits; the state the agent had before is restored when the call ends, answered or not.
func (tool askTool) Execute(_ string, raw json.RawMessage, _ json.RawMessage, _ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
	var params askParams
	if json.Unmarshal(raw, &params) != nil {
		return noOrchestratorAnswerResult()
	}
	presence := tool.presence
	var previous *orchd.AgentState
	defer func() {
		withPresenceLock(presence, func() {
			presence.State.Asking = nil
			if previous != nil {
				presence.State.State = *previous
			}
		})
		publishStatus(presence)
	}()
	key, err := presence.OwnPresenceKey(context.Background(), harnessCtx)
	if err != nil || key == "" {
		return noOrchestratorAnswerResult()
	}
	questionID, err := newQuestionID()
	if err != nil {
		return noOrchestratorAnswerResult()
	}
	now := presence.options.Now()
	askedAt := float64(now.UnixMilli())
	ts := now.UTC().Format(isoMilliLayout)
	question := text.Truncate(params.Question, askQuestionMax)
	if err := tool.daemon.PostQuestion(context.Background(), types.AgentNotice{
		AgentId:    key,
		AskedAt:    askedAt,
		Notice:     orchd.AgentNoticeNoticeQuestion,
		Options:    &[]orchd.QuestionOption{},
		Question:   question,
		QuestionId: questionID,
	}); err != nil {
		return noOrchestratorAnswerResult()
	}
	task := "Q: " + params.Question
	var notification types.BridgeNotification
	withPresenceLock(presence, func() {
		prior := presence.State.State
		previous = &prior
		presence.State.Asking = &PresenceQuestion{Question: question, ID: questionID, TS: ts}
		presence.State.State = orchd.AgentStateAsking
		notification = notificationFor(presence.State, prior, orchd.AgentStateAsking, &task, ts)
	})
	publishStatus(presence)
	tool.notify(notification)
	stopRenotify := repeatNotification(tool.notify, notification)
	defer stopRenotify()
	_, answer, err := presence.WaitAnswer(context.Background(), questionID)
	if err != nil {
		return noOrchestratorAnswerResult()
	}
	return peerToolResult(answer)
}

func noOrchestratorAnswerResult() json.RawMessage {
	return peerToolResult("no answer from " + policy.Term("orch") + " (timeout) - proceed with your best judgment and note the open question in your final reply.")
}

// RegisterAgentTools registers this agent's own tools and lifecycle handlers, and delegates the
// peer-facing surface to RegisterPeerTools. It returns the blocked-signal handler the composition root
// relays the plexer's out-of-band blocked events into; the event channel itself is backend vocabulary
// and is never named here.
func RegisterAgentTools(harness types.HarnessApi, presence *AgentPresence, options types.AgentToolsOptions, settings types.SettingsManager) (func(active bool, label *string), error) {
	if presence == nil {
		return nil, fmt.Errorf("agent presence is required")
	}
	notify := options.Notify
	if notify == nil {
		notify = func(types.BridgeNotification) {}
	}
	refreshLabels := func() {
		if options.RefreshLabels != nil {
			go func() { _ = options.RefreshLabels() }()
		}
	}

	// A worker talks to its spawner through its reply and orch_ask; the peer tools are a lead's, unless the settings give them to workers.
	registerPeers := !options.Worker
	if options.Worker {
		current, err := settings.Current()
		if err != nil {
			return nil, err
		}
		registerPeers = current.Fleet.WorkerPeerTools
	}
	if registerPeers {
		if err := RegisterPeerTools(harness, presence, options.Daemon); err != nil {
			return nil, err
		}
	}
	harness.RegisterTool(askTool{presence: presence, daemon: options.Daemon, notify: notify})

	// ---- lifecycle ----
	// A handler whose identify or status write fails leaves the state as it is; the next lifecycle event tries again.
	harness.On("session_start", func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.SetLastCtx(harnessCtx)
		_ = presence.InitPresence(context.Background(), harnessCtx)
		presence.UpdateSessionRef(harnessCtx)
		presence.UpdateModel(harnessCtx)
		publishStatus(presence)
		_ = presence.ModelControl.OnSessionStart()
		refreshLabels()
		return nil
	})

	harness.On("model_select", func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		if fields, ok := eventHas(event, "model"); ok {
			if model, isObject := decodeAs[map[string]json.RawMessage](fields["model"]); isObject {
				provider, _ := decodeAs[string](model["provider"])
				id, _ := decodeAs[string](model["id"])
				if provider != "" && id != "" {
					withPresenceLock(presence, func() {
						presence.State.Model = &orchd.ModelRef{Provider: provider, Id: id}
					})
					_ = presence.ModelControl.OnModelSelect(ResolvedModel{Provider: provider, ID: id})
				}
			}
		}
		publishStatus(presence)
		return nil
	})

	harness.On("thinking_level_select", func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		if fields, ok := eventHas(event, "level"); ok {
			if level, isString := decodeAs[string](fields["level"]); isString && policy.IsThinkingLevel(level) {
				withPresenceLock(presence, func() {
					presence.State.Thinking = &level
				})
				_ = presence.ModelControl.OnThinkingLevelSelect(types.ThinkingLevel(level))
			}
		}
		publishStatus(presence)
		return nil
	})

	harness.On("before_agent_start", func(event json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.SetLastCtx(harnessCtx)
		if fields, ok := eventHas(event, "prompt"); ok {
			if prompt, isString := decodeAs[string](fields["prompt"]); isString && strings.TrimSpace(prompt) != "" {
				task := workerprompt.PrepareWorkerTask(prompt)
				dispatchID := presence.DispatchIDFor(prompt)
				withPresenceLock(presence, func() {
					presence.State.Task = &task
					presence.State.DispatchID = dispatchID
				})
			}
		}
		return nil
	})

	harness.On("agent_start", func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.SetLastCtx(harnessCtx)
		_ = presence.InitPresence(context.Background(), harnessCtx)
		withPresenceLock(presence, func() {
			started := float64(presence.options.Now().UnixMilli())
			presence.State.State = orchd.AgentStateWorking
			presence.State.StartedAt = &started
			presence.State.FinishedAt = nil
			presence.State.CurrentFile = nil
			presence.State.FilesTouched = []string{}
			presence.State.LastError = nil
			presence.RunFull = nil
		})
		presence.UpdateSessionRef(harnessCtx)
		presence.UpdateModel(harnessCtx)
		publishStatus(presence)
		refreshLabels()
		return nil
	})

	harness.On("turn_end", func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.SetLastCtx(harnessCtx)
		withPresenceLock(presence, func() {
			presence.State.Turns++
		})
		presence.UpdateContextUsage(harnessCtx)
		publishStatus(presence)
		return nil
	})

	harness.On("message_end", func(event json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.SetLastCtx(harnessCtx)
		fields, ok := eventHas(event, "message")
		if !ok || !IsAssistantMessageLike(fields["message"]) {
			return nil
		}
		message, _ := decodeAs[types.AssistantMessageLike](fields["message"])
		body := ExtractText(message.Content)
		if strings.TrimSpace(body) != "" {
			withPresenceLock(presence, func() {
				presence.LastFull = &body
				presence.RunFull = &body
				clipped := text.Truncate(body, LAST_TEXT_MAX)
				presence.State.LastText = &clipped
			})
		}
		if message.Usage != nil {
			usage := *message.Usage
			withPresenceLock(presence, func() {
				presence.State.Tokens.Input += orZero(usage.Input)
				presence.State.Tokens.Output += orZero(usage.Output)
				presence.State.Tokens.CacheRead += orZero(usage.CacheRead)
				presence.State.Tokens.CacheWrite += orZero(usage.CacheWrite)
				presence.State.Cost += session.SessionUsageCost(usage)
			})
		}
		publishStatus(presence)
		return nil
	})

	harness.On("tool_execution_start", func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		fields, ok := eventHas(event, "toolName", "args")
		if !ok {
			return nil
		}
		name, _ := decodeAs[string](fields["toolName"])
		file := currentFileCandidate(fields["args"])
		var write bool
		withPresenceLock(presence, func() {
			previousTool := presence.State.LastTool
			if name != "" {
				tool := name
				presence.State.LastTool = &tool
			}
			if file != "" && (presence.State.CurrentFile == nil || *presence.State.CurrentFile != file) {
				current := file
				presence.State.CurrentFile = &current
			}
			if file != "" && writingTools[name] && !slices.Contains(presence.State.FilesTouched, file) {
				presence.State.FilesTouched = append(presence.State.FilesTouched, file)
			}
			write = shouldWriteToolStatus(previousTool, presence.State.LastTool, file)
		})
		if write {
			publishStatus(presence)
		}
		return nil
	})

	// tool_call is the one hook that can still stop or change a call before it runs.
	harness.On("tool_call", func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		return toolCallGate(presence, options, event)
	})

	// agent_end carries every message from the run. Failures/aborts land as the
	// last assistant message with stopReason "error" | "aborted" + errorMessage
	// (see the harness's AssistantMessage type). No turn_error event exists.
	harness.On("agent_end", func(event json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.SetLastCtx(harnessCtx)
		fields, ok := eventHas(event, "messages")
		if !ok {
			return nil
		}
		messages, isArray := decodeAs[[]json.RawMessage](fields["messages"])
		if !isArray {
			return nil
		}
		if message, failed := finalFailedAssistantMessage(messages); failed {
			recordFailedAgentRun(presence, message, harnessCtx)
		}
		return nil
	})

	// The settle signal fires only when the run will not auto-continue (no retry
	// or compaction continuation pending) — the real "done", unlike agent_end.
	harness.On(options.Identity.SettleEvent, func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		settleAgentRun(presence, harnessCtx)
		return nil
	})

	blockedNotified := false
	onBlockedChange := func(active bool, label *string) {
		var notice *types.BridgeNotification
		withPresenceLock(presence, func() {
			if active {
				if presence.BlockedCount == 0 && !blockedNotified {
					summary := ""
					if label != nil {
						summary = *label
					}
					built := notificationFor(presence.State, presence.State.State, orchd.AgentStateBlocked, &summary, presence.options.Now().UTC().Format(isoMilliLayout))
					notice = &built
					blockedNotified = true
				}
				presence.BlockedCount++
				presence.BlockedMessage = label
				return
			}
			presence.BlockedCount = max(0, presence.BlockedCount-1)
			if presence.BlockedCount == 0 {
				presence.BlockedMessage = nil
				blockedNotified = false
			}
		})
		if notice != nil {
			notify(*notice)
		}
		publishStatus(presence)
	}

	// Not `exited`: a session shutdown is also what `/new` fires, and the
	// process is still here. Exit is the daemon's finding from the recorded
	// process, never a claim the agent writes about itself.
	harness.On("session_shutdown", func(json.RawMessage, types.HarnessContext) json.RawMessage {
		presence.StopPresence()
		publishStatus(presence)
		return nil
	})

	return onBlockedChange, nil
}

// publishStatus writes the presence's current status to orchd. The write is best-effort, as the status is
// rewritten on every lifecycle event.
func publishStatus(presence *AgentPresence) {
	_ = presence.WriteStatus(context.Background())
}

// withPresenceLock runs fn with the presence's state lock held. fn must not call a presence method, which takes the same lock.
func withPresenceLock(presence *AgentPresence, fn func()) {
	presence.mu.Lock()
	defer presence.mu.Unlock()
	fn()
}

// decodeAs decodes raw as a T. A missing value, JSON null and a value of another shape all report false.
func decodeAs[T any](raw json.RawMessage) (T, bool) {
	var value T
	if isMissing(raw) || json.Unmarshal(raw, &value) != nil {
		var zero T
		return zero, false
	}
	return value, true
}

// isMissing reports whether a raw value is absent or JSON null.
func isMissing(raw json.RawMessage) bool {
	return len(raw) == 0 || string(raw) == "null"
}

// eventHas reads a harness event payload as a JSON object that carries every key. A key counts as present
// when its value is null, as the TypeScript `in` check counts it.
func eventHas(event json.RawMessage, keys ...string) (map[string]json.RawMessage, bool) {
	fields, ok := decodeAs[map[string]json.RawMessage](event)
	if !ok {
		return nil, false
	}
	for _, key := range keys {
		if _, present := fields[key]; !present {
			return nil, false
		}
	}
	return fields, true
}

// orZero is the value of an optional count, or zero when it is absent.
func orZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

// sameOptional reports whether two optional strings are both absent, or both present with the same value.
func sameOptional(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// newQuestionID mints the random id of one question: questionIDLength base-36 digits.
func newQuestionID() (string, error) {
	random := make([]byte, questionIDLength)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	id := make([]byte, questionIDLength)
	for i, b := range random {
		id[i] = base36Digits[int(b)%len(base36Digits)]
	}
	return string(id), nil
}

// repeatNotification sends notification again every reNotifyInterval until the returned stop function is called.
func repeatNotification(notify types.BridgeNotifier, notification types.BridgeNotification) func() {
	ticker := time.NewTicker(reNotifyInterval)
	done := make(chan struct{})
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				notify(notification)
			case <-done:
				return
			}
		}
	}()
	return func() { close(done) }
}

// notificationModel names the model the way a notification shows it: "id:thinking", with no trailing colon.
func notificationModel(model *orchd.ModelRef, thinking *string) *string {
	if model == nil {
		return nil
	}
	label := model.Id + ":"
	if thinking != nil {
		label += *thinking
	}
	label = strings.TrimSuffix(label, ":")
	return &label
}

// notificationAgent names the agent the way a notification shows it: its recorded label, or its id when it has none.
func notificationAgent(state AgentPresenceState) *string {
	if state.Label != nil {
		return state.Label
	}
	agent := state.Agent
	return &agent
}

// notificationFor builds the state-change notification for the agent whose presence state is state.
func notificationFor(state AgentPresenceState, oldState, newState orchd.AgentState, task *string, ts string) types.BridgeNotification {
	return types.BridgeNotification{
		Key:      state.Key,
		Agent:    notificationAgent(state),
		Tab:      state.TabLabel,
		Model:    notificationModel(state.Model, state.Thinking),
		OldState: oldState,
		NewState: newState,
		Task:     task,
		Ts:       ts,
	}
}

// currentFileCandidate is the file a tool call names: the first of path, file_path and filePath that is not
// null, when it is a string. It is "" when the call names no file.
func currentFileCandidate(args json.RawMessage) string {
	fields, ok := decodeAs[map[string]json.RawMessage](args)
	if !ok {
		return ""
	}
	for _, key := range []string{"path", "file_path", "filePath"} {
		if isMissing(fields[key]) {
			continue
		}
		candidate, _ := decodeAs[string](fields[key])
		return candidate
	}
	return ""
}

// shouldWriteToolStatus reports whether a tool start changes what the status shows: the tool changed, or the call names a file.
func shouldWriteToolStatus(previousTool, currentTool *string, file string) bool {
	return !sameOptional(previousTool, currentTool) || file != ""
}

// messageStopReason is the stop reason of an assistant message, or "" when it has none.
func messageStopReason(message types.AssistantMessageLike) string {
	if message.StopReason == nil {
		return ""
	}
	return *message.StopReason
}

// finalFailedAssistantMessage is the last assistant message of a run, when that message stopped on an error or an abort.
func finalFailedAssistantMessage(messages []json.RawMessage) (types.AssistantMessageLike, bool) {
	for i := len(messages) - 1; i >= 0; i-- {
		if !IsAssistantMessageLike(messages[i]) {
			continue
		}
		message, _ := decodeAs[types.AssistantMessageLike](messages[i])
		if reason := messageStopReason(message); reason != "error" && reason != "aborted" {
			return types.AssistantMessageLike{}, false
		}
		return message, true
	}
	return types.AssistantMessageLike{}, false
}

// failedAssistantError is the error a failed assistant message reports: its own error text, or the stop reason.
func failedAssistantError(message types.AssistantMessageLike) string {
	if message.ErrorMessage != nil && strings.TrimSpace(*message.ErrorMessage) != "" {
		return *message.ErrorMessage
	}
	if messageStopReason(message) == "aborted" {
		return "aborted"
	}
	return "error"
}

// recordFailedAgentRun records a run that ended on an error or an abort: its state, its error, and the text it produced with the error after it.
func recordFailedAgentRun(presence *AgentPresence, message types.AssistantMessageLike, harnessCtx types.HarnessContext) {
	stopReason := orchd.AgentStateError
	if messageStopReason(message) == "aborted" {
		stopReason = orchd.AgentStateAborted
	}
	errorText := failedAssistantError(message)
	partial := ExtractText(message.Content)
	finished := float64(presence.options.Now().UnixMilli())
	withPresenceLock(presence, func() {
		presence.State.State = stopReason
		presence.State.LastError = &errorText
		presence.State.FinishedAt = &finished
	})
	presence.UpdateContextUsage(harnessCtx)
	finalText := "[" + string(stopReason) + "] " + errorText
	if trimmed := strings.TrimSpace(partial); trimmed != "" {
		finalText = trimmed + "\n\n" + finalText
	}
	withPresenceLock(presence, func() {
		presence.LastFull = &finalText
		presence.RunFull = &finalText
		clipped := text.Truncate(finalText, LAST_TEXT_MAX)
		presence.State.LastText = &clipped
	})
	_ = presence.WriteResult(context.Background(), finalText)
	publishStatus(presence)
}

// completeSettledAgentRun marks a settled run terminal: done when it produced text, idle when it did not. A
// settled turn is terminal even when its assistant content is empty (for example a tool-only turn). The
// status is published once more at the end, even after an error, so the agent never stays working.
func completeSettledAgentRun(presence *AgentPresence, harnessCtx types.HarnessContext) {
	var finalText string
	withPresenceLock(presence, func() {
		state := orchd.AgentStateIdle
		if presence.RunFull != nil {
			finalText = *presence.RunFull
		}
		if finalText != "" {
			state = orchd.AgentStateDone
		}
		presence.State.State = state
		finished := float64(presence.options.Now().UnixMilli())
		presence.State.FinishedAt = &finished
	})
	if harnessCtx != nil {
		presence.UpdateContextUsage(harnessCtx)
	}
	if finalText != "" {
		if err := presence.WriteResult(context.Background(), finalText); err != nil {
			withPresenceLock(presence, func() {
				message := util.ErrorMessage(err)
				presence.State.LastError = &message
				presence.State.State = orchd.AgentStateError
			})
		}
	}
	publishStatus(presence)
}

// settleAgentRun handles the settle signal. A run that agent_end already recorded as an error or an abort keeps
// that state; the context is refreshed and the status published.
func settleAgentRun(presence *AgentPresence, harnessCtx types.HarnessContext) {
	if harnessCtx != nil {
		presence.SetLastCtx(harnessCtx)
	}
	var terminal bool
	withPresenceLock(presence, func() {
		terminal = presence.State.State == orchd.AgentStateError || presence.State.State == orchd.AgentStateAborted
	})
	if terminal {
		if harnessCtx != nil {
			presence.UpdateContextUsage(harnessCtx)
		}
		publishStatus(presence)
		return
	}
	completeSettledAgentRun(presence, harnessCtx)
}

// toolCallGate is the tool_call hook. A read-only agent is refused every call that is not a read, or a write
// inside its output directory. A shell call of a session orchd knows asks orchd's gate, and the gate rules on
// it. When the gate rewrites the call, the hook returns {"input": ...}: the call's input with the command the
// gate chose in place of its own, and the lock wait added to its timeout. Any other allowed call returns nothing.
func toolCallGate(presence *AgentPresence, options types.AgentToolsOptions, event json.RawMessage) json.RawMessage {
	fields, ok := eventHas(event, "toolName", "input")
	if !ok {
		return nil
	}
	toolName, isName := decodeAs[string](fields["toolName"])
	if !isName {
		return nil
	}
	rawInput := fields["input"]
	inputValue, _ := decodeAs[any](rawInput)
	if options.ReadOnly != nil {
		gate := policy.ReadOnlyGateData{Out: options.ReadOnly.Out, Cwd: options.ReadOnly.Cwd, Tools: options.ReadOnly.Tools}
		if refusal := policy.ReadOnlyRefusal(gate, toolName, inputValue); refusal != nil {
			return blockedCall(*refusal)
		}
	}
	var key string
	withPresenceLock(presence, func() {
		key = presence.State.Key
	})
	if key == "" || !slices.Contains(options.Identity.Tools.Shells, toolName) {
		return nil
	}
	inputFields, isObject := decodeAs[map[string]json.RawMessage](rawInput)
	if !isObject {
		return nil
	}
	command, isCommand := decodeAs[string](inputFields["command"])
	if !isCommand {
		return nil
	}
	if !shapes.IsJsonValue(inputValue) {
		return blockedCall(policy.NoRuling)
	}
	var input orchd.JsonValue
	if json.Unmarshal(rawInput, &input) != nil {
		return blockedCall(policy.NoRuling)
	}
	cwd, _ := os.Getwd()
	params, _ := json.Marshal(wire.ToolGateParams{Key: key, Cwd: cwd, Tool: toolName, Input: input, Command: &command, Env: map[string]string{}})
	response, err := options.Daemon.Ask(context.Background(), types.RpcMethod("tool-gate"), params)
	if err != nil || isMissing(response) {
		return blockedCall(policy.NoRuling)
	}
	var ruling orchd.ToolGateResult
	if json.Unmarshal(response, &ruling) != nil {
		return blockedCall(policy.NoRuling)
	}
	kind, err := ruling.Kind()
	if err != nil {
		return blockedCall(policy.NoRuling)
	}
	switch kind {
	case orchd.ToolGateResultKindRun:
		return nil
	case orchd.ToolGateResultKindRefuse:
		refusal, err := ruling.AsRefuse()
		if err != nil {
			return blockedCall(policy.NoRuling)
		}
		return blockedCall(refusal.Reason)
	case orchd.ToolGateResultKindLock:
		lock, err := ruling.AsLock()
		if err != nil {
			return blockedCall(policy.NoRuling)
		}
		return rewrittenCall(inputFields, lock.Command, lock.LockWaitMs)
	default:
		return blockedCall(policy.NoRuling)
	}
}

// blockedCall is the tool_call result that stops the call, with the reason the model is told.
func blockedCall(reason string) json.RawMessage {
	data, _ := json.Marshal(struct {
		Block  bool   `json:"block"`
		Reason string `json:"reason"`
	}{Block: true, Reason: reason})
	return data
}

// rewrittenCall is the tool_call result of a call the gate rewrote: its input with command in place of its own.
// The host's shell timeout is in seconds and absent means none; the lock wait must not eat it, so it is added
// to a timeout that is set.
func rewrittenCall(inputFields map[string]json.RawMessage, command string, lockWaitMs float64) json.RawMessage {
	commandJSON, _ := json.Marshal(command)
	inputFields["command"] = commandJSON
	if timeout, isNumber := decodeAs[float64](inputFields["timeout"]); isNumber {
		timeoutJSON, _ := json.Marshal(timeout + math.Ceil(lockWaitMs/float64(units.MSPerSecond)))
		inputFields["timeout"] = timeoutJSON
	}
	input, _ := json.Marshal(inputFields)
	data, _ := json.Marshal(struct {
		Input json.RawMessage `json:"input"`
	}{Input: input})
	return data
}

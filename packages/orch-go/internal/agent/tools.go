package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// base36Digits are the digits of a base-36 random identifier, in order.
const base36Digits = "0123456789abcdefghijklmnopqrstuvwxyz"

// questionIDLength is the number of random base-36 digits in one question id.
const questionIDLength = 8

// askQuestionMax is the longest question text orch_ask keeps.
const askQuestionMax = 200

// isoMilliLayout formats a time the way JavaScript's toISOString does: UTC, with milliseconds.
const isoMilliLayout = "2006-01-02T15:04:05.000Z07:00"

// isWritingTool is true for the harness tools whose target file orch records as touched.
func isWritingTool(name string) bool {
	switch name {
	case "edit", "write", "multi_edit", "apply_patch":
		return true
	}
	return false
}

type askParams struct {
	Question string `json:"question"`
}

type askToolProperty struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

type askToolParameters struct {
	Type       string                     `json:"type"`
	Properties map[string]askToolProperty `json:"properties"`
	Required   []string                   `json:"required"`
}

// askTool is orch_ask: it asks the orchestrator a blocking question and waits for its answer.
type askTool struct {
	presence *agentPresence
	daemon   types.AgentToolsDaemon
	notify   types.BridgeNotifier
}

func (tool askTool) Name() string                  { return "orch_ask" }
func (tool askTool) Label() orchd.Optional[string] { return orchd.Some("Ask " + policy.Term("orch")) }
func (tool askTool) Description() string {
	return "Ask the " + policy.Term("orch") + " a blocking question and wait for its answer."
}
func (tool askTool) PromptSnippet() orchd.Optional[string] {
	return orchd.Some("Ask the " + policy.Term("orch") + " a blocking decision question and wait for its answer")
}
func (tool askTool) PromptGuidelines() []string {
	return []string{"Use orch_ask when blocked on a decision the " + policy.Term("orch") + " must make (ambiguous spec, missing file, risky choice) - it blocks until the " + policy.Term("orch") + " answers; do not use it for things you can verify yourself."}
}
func (askTool) Parameters() json.RawMessage {
	data, _ := json.Marshal(askToolParameters{
		Type: "object",
		Properties: map[string]askToolProperty{
			"question": {Type: "string", Description: "Decision question for the " + policy.Term("orch")},
		},
		Required: []string{"question"},
	})
	return data
}

// Execute asks the orchestrator and returns its answer. The question is recorded as this agent's asking state
// while it waits; the state the agent had before is restored when the call ends, answered or not.
func (tool askTool) Execute(_ types.ToolCallId, raw json.RawMessage, _ json.RawMessage, _ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
	var params askParams
	if json.Unmarshal(raw, &params) != nil {
		return tool.timedOut()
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
		return tool.timedOut()
	}
	questionIDText, err := shared.MintRandomID(questionIDLength, base36Digits)
	if err != nil {
		return tool.timedOut()
	}
	questionID := types.QuestionId(questionIDText)
	now := presence.options.now()
	askedAt := float64(now.UnixMilli())
	ts := now.UTC().Format(isoMilliLayout)
	question := text.Truncate(params.Question, askQuestionMax)
	if err := tool.daemon.PostQuestion(context.Background(), types.AgentNotice{
		AgentId:    key,
		AskedAt:    askedAt,
		Notice:     orchd.AgentNoticeNoticeQuestion,
		Options:    []orchd.QuestionOption{},
		Question:   question,
		QuestionId: string(questionID),
	}); err != nil {
		return tool.timedOut()
	}
	task := "Q: " + params.Question
	var notification orchd.NotifyRequest
	withPresenceLock(presence, func() {
		prior := presence.State.State
		previous = &prior
		presence.State.Asking = &presenceQuestion{Question: question, ID: questionID, TS: ts}
		presence.State.State = orchd.AgentStateAsking
		notification = notificationFor(presence.State, prior, orchd.AgentStateAsking, task, ts)
	})
	publishStatus(presence)
	tool.notify(notification)
	_, answer, err := presence.waitAnswer(context.Background(), questionID)
	if err != nil {
		return tool.timedOut()
	}
	return peerToolResult(answer)
}

func (askTool) timedOut() json.RawMessage {
	return peerToolResult("no answer from " + policy.Term("orch") + " (timeout) - proceed with your best judgment and note the open question in your final reply.")
}

// registerAgentTools registers this agent's own tools and lifecycle handlers, and delegates the
// peer-facing surface to registerPeerTools.
func registerAgentTools(harness types.HarnessApi, presence *agentPresence, options types.AgentToolsOptions, settings types.SettingsManager) error {
	if presence == nil {
		return fmt.Errorf("agent presence is required")
	}
	notify := options.Notify
	if notify == nil {
		notify = func(orchd.NotifyRequest) {}
	}
	refreshLabels := func() {
		if options.RefreshLabels != nil {
			go func() { presence.report("presence.refresh-labels-failed", options.RefreshLabels()) }()
		}
	}

	// A worker talks to its spawner through its reply and orch_ask; the peer tools are a lead's, unless the settings give them to workers.
	registerPeers := !options.Worker
	if options.Worker {
		current, err := settings.Current()
		if err != nil {
			return err
		}
		registerPeers = current.Fleet.WorkerPeerTools
	}
	if registerPeers {
		if err := registerPeerTools(harness, presence, options.Daemon); err != nil {
			return err
		}
	}
	harness.RegisterTool(askTool{presence: presence, daemon: options.Daemon, notify: notify})

	// ---- lifecycle ----
	// A handler whose identify or status write fails leaves the state as it is; the next lifecycle event tries again.
	harness.On("session_start", func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.setLastCtx(harnessCtx)
		presence.report("presence.init-failed", presence.initPresence(context.Background(), harnessCtx))
		presence.updateSessionRef(harnessCtx)
		presence.updateModel(harnessCtx)
		publishStatus(presence)
		presence.report("presence.session-start-control-failed", presence.ModelControl.onSessionStart())
		refreshLabels()
		return nil
	})

	harness.On("model_select", buildModelSelectHook(presence))

	harness.On("thinking_level_select", buildThinkingSelectHook(presence))

	harness.On("before_agent_start", buildTaskStartHook(presence))

	harness.On("agent_start", func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.setLastCtx(harnessCtx)
		presence.report("presence.init-failed", presence.initPresence(context.Background(), harnessCtx))
		withPresenceLock(presence, func() {
			started := float64(presence.options.now().UnixMilli())
			presence.State.State = orchd.AgentStateWorking
			presence.State.StartedAt = orchd.Some(started)
			presence.State.FinishedAt = orchd.Optional[float64]{}
			presence.State.CurrentFile = orchd.Optional[string]{}
			presence.State.FilesTouched = []string{}
			presence.State.LastError = orchd.Optional[string]{}
			presence.runFull = orchd.Optional[string]{}
		})
		presence.updateSessionRef(harnessCtx)
		presence.updateModel(harnessCtx)
		publishStatus(presence)
		refreshLabels()
		return nil
	})

	harness.On("turn_end", func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.setLastCtx(harnessCtx)
		withPresenceLock(presence, func() {
			presence.State.Turns++
		})
		presence.updateContextUsage(harnessCtx)
		publishStatus(presence)
		return nil
	})

	harness.On("message_end", buildMessageEndHook(presence))

	harness.On("tool_execution_start", buildToolStartHook(presence))

	// tool_call is the one hook that can still stop or change a call before it runs.
	harness.On("tool_call", func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		return toolCallGate(presence, options, event)
	})

	// agent_end carries every message from the run. Failures/aborts land as the
	// last assistant message with stopReason "error" | "aborted" + errorMessage
	// (see the harness's AssistantMessage type). No turn_error event exists.
	harness.On("agent_end", buildAgentEndHook(presence))

	// The settle signal fires only when the run will not auto-continue (no retry
	// or compaction continuation pending) — the real "done", unlike agent_end.
	harness.On(options.Identity.SettleEvent, func(_ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		settleAgentRun(presence, harnessCtx)
		return nil
	})

	// Not `exited`: a session shutdown is also what `/new` fires, and the
	// process is still here. Exit is the daemon's finding from the recorded
	// process, never a claim the agent writes about itself.
	harness.On("session_shutdown", func(json.RawMessage, types.HarnessContext) json.RawMessage {
		presence.stopPresence()
		publishStatus(presence)
		return nil
	})

	return nil
}

// buildModelSelectHook is the model_select hook: it records the model the user picked and tells the model control.
func buildModelSelectHook(presence *agentPresence) func(json.RawMessage, types.HarnessContext) json.RawMessage {
	return func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		if fields, ok := eventHas(event, "model"); ok {
			if model, isObject := decodeAs[map[string]json.RawMessage](fields["model"]); isObject {
				provider, hasProvider := decodeAs[string](model["provider"])
				id, hasID := decodeAs[string](model["id"])
				if hasProvider && hasID && provider != "" && id != "" {
					withPresenceLock(presence, func() {
						presence.State.Model = &orchd.ModelRef{Provider: provider, Id: id}
					})
					presence.report("presence.model-select-control-failed", presence.ModelControl.onModelSelect(resolvedModel{Provider: provider, ID: types.ModelId(id)}))
				}
			}
		}
		publishStatus(presence)
		return nil
	}
}

// buildThinkingSelectHook is the thinking_level_select hook: it records the thinking level the user picked.
func buildThinkingSelectHook(presence *agentPresence) func(json.RawMessage, types.HarnessContext) json.RawMessage {
	return func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		if fields, ok := eventHas(event, "level"); ok {
			if level, isString := decodeAs[string](fields["level"]); isString && policy.IsThinkingLevel(level) {
				withPresenceLock(presence, func() {
					presence.State.Thinking = orchd.Some(level)
				})
				presence.report("presence.thinking-select-control-failed", presence.ModelControl.onThinkingLevelSelect(types.ThinkingLevel(level)))
			}
		}
		publishStatus(presence)
		return nil
	}
}

// buildTaskStartHook is the before_agent_start hook: it records the task the prompt starts.
func buildTaskStartHook(presence *agentPresence) func(json.RawMessage, types.HarnessContext) json.RawMessage {
	return func(event json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.setLastCtx(harnessCtx)
		if fields, ok := eventHas(event, "prompt"); ok {
			if prompt, isString := decodeAs[string](fields["prompt"]); isString && js.Trim(prompt) != "" {
				task := workerprompt.PrepareWorkerTask(prompt)
				dispatchID := presence.dispatchIDFor(prompt)
				withPresenceLock(presence, func() {
					presence.State.Task = orchd.Some(task)
					presence.State.DispatchID = dispatchID
				})
			}
		}
		return nil
	}
}

// buildMessageEndHook is the message_end hook: it records an assistant message's text and token usage.
func buildMessageEndHook(presence *agentPresence) func(json.RawMessage, types.HarnessContext) json.RawMessage {
	return func(event json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.setLastCtx(harnessCtx)
		fields, ok := eventHas(event, "message")
		if !ok || !isAssistantMessageLike(fields["message"]) {
			return nil
		}
		message, ok := decodeAs[types.AssistantMessageLike](fields["message"])
		if !ok {
			return nil
		}
		body := extractText(message.Content)
		if js.Trim(body) != "" {
			recordFullText(presence, body)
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
	}
}

// buildToolStartHook is the tool_execution_start hook: it records the tool the agent started and the file it touches.
func buildToolStartHook(presence *agentPresence) func(json.RawMessage, types.HarnessContext) json.RawMessage {
	return func(event json.RawMessage, _ types.HarnessContext) json.RawMessage {
		name, args, ok := toolEvent(event, "args")
		if !ok {
			return nil
		}
		file := currentFileCandidate(args)
		var write bool
		withPresenceLock(presence, func() {
			previousTool := presence.State.LastTool
			if name != "" {
				tool := name
				presence.State.LastTool = orchd.Some(tool)
			}
			if file != "" && (!presence.State.CurrentFile.Set || presence.State.CurrentFile.Value != file) {
				current := file
				presence.State.CurrentFile = orchd.Some(current)
			}
			if file != "" && isWritingTool(name) && !slices.Contains(presence.State.FilesTouched, file) {
				presence.State.FilesTouched = append(presence.State.FilesTouched, file)
			}
			write = shouldWriteToolStatus(previousTool, presence.State.LastTool, file)
		})
		if write {
			publishStatus(presence)
		}
		return nil
	}
}

// buildAgentEndHook is the agent_end hook: it records a run that ended on a failed assistant message.
func buildAgentEndHook(presence *agentPresence) func(json.RawMessage, types.HarnessContext) json.RawMessage {
	return func(event json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
		presence.setLastCtx(harnessCtx)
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
	}
}

// publishStatus writes the presence's current status to orchd. A failed write is logged, as the status is
// rewritten on every lifecycle event.
func publishStatus(presence *agentPresence) {
	presence.report("presence.status-write-failed", presence.writeStatus(context.Background()))
}

// withPresenceLock runs fn with the presence's state lock held. fn must not call a presence method, which takes the same lock.
func withPresenceLock(presence *agentPresence, fn func()) {
	presence.mu.Lock()
	defer presence.mu.Unlock()
	fn()
}

// recordFullText records full as the agent's last full text, and its clipped form as the last text.
func recordFullText(presence *agentPresence, full string) {
	withPresenceLock(presence, func() {
		presence.lastFull = orchd.Some(full)
		presence.runFull = orchd.Some(full)
		presence.State.LastText = orchd.Some(text.Truncate(full, last_text_max))
	})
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
func orZero(value orchd.Optional[float64]) float64 {
	if !value.Set {
		return 0
	}
	return value.Value
}

// notificationModel names the model the way a notification shows it: "id:thinking", with no trailing colon.
func notificationModel(model *orchd.ModelRef, thinking orchd.Optional[string]) orchd.Optional[string] {
	if model == nil {
		return orchd.Optional[string]{}
	}
	return orchd.Some(strings.TrimSuffix(model.Id+":"+thinking.Value, ":"))
}

// notificationAgent names the agent the way a notification shows it: its recorded label, or its id when it has none.
func notificationAgent(state agentPresenceState) orchd.Optional[string] {
	if state.Label.Set {
		return state.Label
	}
	return orchd.Some(string(state.Agent))
}

// notificationFor builds the state-change notification for the agent whose presence state is state.
func notificationFor(state agentPresenceState, oldState, newState orchd.AgentState, task string, ts string) orchd.NotifyRequest {
	return orchd.NotifyRequest{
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
		candidate, ok := decodeAs[string](fields[key])
		if !ok {
			return ""
		}
		return candidate
	}
	return ""
}

// shouldWriteToolStatus reports whether a tool start changes what the status shows: the tool changed, or the call names a file.
func shouldWriteToolStatus(previousTool, currentTool orchd.Optional[string], file string) bool {
	return previousTool != currentTool || file != ""
}

// messageStopReason is the stop reason of an assistant message, or "" when it has none.
func messageStopReason(message types.AssistantMessageLike) string {
	if !message.StopReason.Set {
		return ""
	}
	return message.StopReason.Value
}

// finalFailedAssistantMessage is the last assistant message of a run, when that message stopped on an error or an abort.
func finalFailedAssistantMessage(messages []json.RawMessage) (types.AssistantMessageLike, bool) {
	for i := len(messages) - 1; i >= 0; i-- {
		if !isAssistantMessageLike(messages[i]) {
			continue
		}
		message, ok := decodeAs[types.AssistantMessageLike](messages[i])
		if !ok {
			continue
		}
		if reason := messageStopReason(message); reason != "error" && reason != "aborted" {
			return types.AssistantMessageLike{}, false
		}
		return message, true
	}
	return types.AssistantMessageLike{}, false
}

// failedAssistantError is the error a failed assistant message reports: its own error text, or the stop reason.
func failedAssistantError(message types.AssistantMessageLike) string {
	if message.ErrorMessage.Set && js.Trim(message.ErrorMessage.Value) != "" {
		return message.ErrorMessage.Value
	}
	if messageStopReason(message) == "aborted" {
		return "aborted"
	}
	return "error"
}

// recordFailedAgentRun records a run that ended on an error or an abort: its state, its error, and the text it produced with the error after it.
func recordFailedAgentRun(presence *agentPresence, message types.AssistantMessageLike, harnessCtx types.HarnessContext) {
	stopReason := orchd.AgentStateError
	if messageStopReason(message) == "aborted" {
		stopReason = orchd.AgentStateAborted
	}
	errorText := failedAssistantError(message)
	partial := extractText(message.Content)
	finished := float64(presence.options.now().UnixMilli())
	withPresenceLock(presence, func() {
		presence.State.State = stopReason
		presence.State.LastError = orchd.Some(errorText)
		presence.State.FinishedAt = orchd.Some(finished)
	})
	presence.updateContextUsage(harnessCtx)
	finalText := "[" + string(stopReason) + "] " + errorText
	if trimmed := js.Trim(partial); trimmed != "" {
		finalText = trimmed + "\n\n" + finalText
	}
	recordFullText(presence, finalText)
	presence.report("presence.result-write-failed", presence.writeResult(context.Background(), finalText))
	publishStatus(presence)
}

// completeSettledAgentRun marks a settled run terminal: done when it produced text, idle when it did not. A
// settled turn is terminal even when its assistant content is empty (for example a tool-only turn). The
// status is published once more at the end, even after an error, so the agent never stays working.
func completeSettledAgentRun(presence *agentPresence, harnessCtx types.HarnessContext) {
	var finalText string
	withPresenceLock(presence, func() {
		state := orchd.AgentStateIdle
		if presence.runFull.Set {
			finalText = presence.runFull.Value
		}
		if finalText != "" {
			state = orchd.AgentStateDone
		}
		presence.State.State = state
		finished := float64(presence.options.now().UnixMilli())
		presence.State.FinishedAt = orchd.Some(finished)
	})
	if harnessCtx != nil {
		presence.updateContextUsage(harnessCtx)
	}
	if finalText != "" {
		if err := presence.writeResult(context.Background(), finalText); err != nil {
			withPresenceLock(presence, func() {
				message := err.Error()
				presence.State.LastError = orchd.Some(message)
				presence.State.State = orchd.AgentStateError
			})
		}
	}
	publishStatus(presence)
}

// settleAgentRun handles the settle signal. A run that agent_end already recorded as an error or an abort keeps
// that state; the context is refreshed and the status published.
func settleAgentRun(presence *agentPresence, harnessCtx types.HarnessContext) {
	if harnessCtx != nil {
		presence.setLastCtx(harnessCtx)
	}
	var terminal bool
	withPresenceLock(presence, func() {
		terminal = presence.State.State == orchd.AgentStateError || presence.State.State == orchd.AgentStateAborted
	})
	if terminal {
		if harnessCtx != nil {
			presence.updateContextUsage(harnessCtx)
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
func toolCallGate(presence *agentPresence, options types.AgentToolsOptions, event json.RawMessage) json.RawMessage {
	toolName, rawInput, ok := toolEvent(event, "input")
	if !ok {
		return nil
	}
	if refusal := readOnlyRefusedCall(options, toolName, rawInput); refusal != nil {
		return refusal
	}
	var key string
	withPresenceLock(presence, func() {
		key = presence.State.Key
	})
	if key == "" || !slices.Contains(options.Identity.Tools.Shells, toolName) {
		return nil
	}
	inputFields, command, ok := shellCommandInput(rawInput)
	if !ok {
		return nil
	}
	return askToolGate(options, key, toolName, rawInput, inputFields, command)
}

// readOnlyRefusedCall is the refusal of a call a read-only agent may not make, or nil when the call is allowed.
func readOnlyRefusedCall(options types.AgentToolsOptions, toolName string, rawInput json.RawMessage) json.RawMessage {
	if options.ReadOnly == nil {
		return nil
	}
	gate := policy.ReadOnlyGateData{Out: options.ReadOnly.Out, Cwd: options.ReadOnly.Cwd, Tools: options.ReadOnly.Tools}
	if refusal := policy.ReadOnlyRefusal(gate, toolName, rawInput); refusal != nil {
		return blockedCall(*refusal)
	}
	return nil
}

// shellCommandInput decodes a shell call's input object and its command. It reports false when either is not what a shell call carries.
func shellCommandInput(rawInput json.RawMessage) (map[string]json.RawMessage, string, bool) {
	inputFields, isObject := decodeAs[map[string]json.RawMessage](rawInput)
	if !isObject {
		return nil, "", false
	}
	command, isCommand := decodeAs[string](inputFields["command"])
	if !isCommand {
		return nil, "", false
	}
	return inputFields, command, true
}

// askToolGate sends a shell call to orchd's tool gate and returns the hook result for the gate's ruling.
func askToolGate(options types.AgentToolsOptions, key, toolName string, rawInput json.RawMessage, inputFields map[string]json.RawMessage, command string) json.RawMessage {
	var input orchd.JsonValue
	if json.Unmarshal(rawInput, &input) != nil {
		return blockedCall(policy.NoRuling)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return blockedCall(policy.NoRuling)
	}
	params, err := json.Marshal(wire.ToolGateParams{Key: key, Cwd: cwd, Tool: toolName, Input: &input, Command: orchd.Some(command), Env: map[string]string{}})
	if err != nil {
		return blockedCall(policy.NoRuling)
	}
	response, err := options.Daemon.Ask(context.Background(), types.RpcMethod("tool-gate"), params)
	if err != nil || isMissing(response) {
		return blockedCall(policy.NoRuling)
	}
	var ruling orchd.ToolGateResult
	if json.Unmarshal(response, &ruling) != nil {
		return blockedCall(policy.NoRuling)
	}
	return gateRulingReply(ruling, inputFields)
}

// gateRulingReply is the hook result for one tool gate ruling: nothing to run, a refusal, or a rewritten call.
func gateRulingReply(ruling orchd.ToolGateResult, inputFields map[string]json.RawMessage) json.RawMessage {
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

// toolEvent reads a tool event's tool name and its raw argsKey field.
func toolEvent(event json.RawMessage, argsKey string) (string, json.RawMessage, bool) {
	fields, ok := eventHas(event, "toolName", argsKey)
	if !ok {
		return "", nil, false
	}
	name, isName := decodeAs[string](fields["toolName"])
	return name, fields[argsKey], isName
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

package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"

	client "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// hookPayload is the JSON a Claude hook event sends on stdin, read one time. raw keeps every field, in order,
// for the event's summary.
type hookPayload struct {
	raw            *Record
	transcriptPath types.Null[string]
	sessionID      types.Null[string]
	hookEvent      types.Null[string]
	model          *orchd.ModelRef
	source         string
	cwd            types.Null[string]
	prompt         types.Null[string]
	message        types.Null[string]
	lastAssistant  types.Null[string]
	errorText      types.Null[string]
	errorDetails   types.Null[string]
	wakesLater     bool
	toolName       types.Null[string]
	toolInput      *Record
}

// UnmarshalJSON reads a hook payload from a JSON object.
func (p *hookPayload) UnmarshalJSON(data []byte) error {
	var raw Record
	if err := raw.UnmarshalJSON(data); err != nil {
		return err
	}
	*p = payloadOf(&raw)
	return nil
}

func payloadOf(raw *Record) hookPayload {
	toolName, hasTool := raw.Text("tool_name")
	toolInput, hasInput := raw.Object("tool_input")
	payload := hookPayload{
		raw:            raw,
		transcriptPath: firstText(raw, "transcript_path", "transcriptPath"),
		sessionID:      firstText(raw, "session_id", "sessionId"),
		hookEvent:      firstText(raw, "hook_event_name"),
		model:          modelOf(raw),
		cwd:            firstText(raw, "cwd"),
		prompt:         firstText(raw, "prompt"),
		message:        firstText(raw, "message"),
		lastAssistant:  firstText(raw, "last_assistant_message"),
		errorText:      firstText(raw, "error"),
		errorDetails:   firstText(raw, "error_details"),
		wakesLater:     raw.ListLength("background_tasks")+raw.ListLength("session_crons") > 0,
	}
	payload.source, _ = raw.Text("source")
	if hasTool && hasInput {
		payload.toolName = types.Null[string]{Set: true, Value: toolName}
		payload.toolInput = toolInput
	}
	return payload
}

// firstSet is the value under the first of keys that is present and not null.
func firstSet(raw *Record, keys ...string) Value {
	for _, key := range keys {
		switch raw.Get(key).(type) {
		case nil, nullValue:
		case *Record, boolValue, listValue, numberValue, textValue:
			return raw.Get(key)
		}
	}
	return nil
}

// firstText is the trimmed text under the first of keys that is present and not null, or nil when that value is
// no text or blank.
func firstText(raw *Record, keys ...string) types.Null[string] {
	switch value := firstSet(raw, keys...).(type) {
	case textValue:
		if text := textTrimmed(string(value)); text != nil {
			return types.Null[string]{Set: true, Value: *text}
		}
	case nullValue, boolValue, numberValue, listValue, *Record, nil:
	}
	return types.Null[string]{}
}

func textTrimmed(value string) *string {
	return text.TextString(value)
}

func textPointer(value types.Null[string]) *string {
	if !value.Set {
		return nil
	}
	text := value.Value
	return &text
}

// modelOf is the model a payload names, as provider and id, or nil when it names none. A model given as a
// string is an anthropic model; a model given as an object carries its own provider, which defaults to anthropic.
func modelOf(raw *Record) *orchd.ModelRef {
	switch model := firstSet(raw, "model", "model_id", "modelId").(type) {
	case textValue:
		if id := textTrimmed(string(model)); id != nil {
			return &orchd.ModelRef{Provider: "anthropic", Id: *id}
		}
	case *Record:
		id, ok := model.Text("id")
		if !ok {
			return nil
		}
		provider, ok := model.Text("provider")
		if !ok {
			provider = "anthropic"
		}
		return &orchd.ModelRef{Provider: provider, Id: id}
	case boolValue, listValue, nullValue, numberValue:
	}
	return nil
}

// hook is one run of the hook command: the event's payload, the session that reports it, and the settings it
// reports with.
type hook struct {
	ctx      context.Context
	input    hookPayload
	stdout   io.Writer
	cwd      string
	key      string
	orchDir  types.OrchDir
	settings types.OrchSettings
	project  string
	now      func() time.Time
}

// RunHook runs the hook command for one event. args are the command's arguments, which name the event, and stdin
// carries the event's JSON payload. A session orch did not spawn reports nothing. Every other session's event is
// reported to orchd, and a tool call's ruling is printed on stdout for Claude Code to read.
func RunHook(ctx context.Context, reg *settings.Registry, args []string, stdin io.Reader, stdout io.Writer, now func() time.Time) error {
	input := readJsonStdin(stdin)
	session, err := client.ResolvePresenceSession(reg, os.Getenv)
	if err != nil {
		return err
	}
	var orch client.PresenceSessionOK
	switch resolved := session.(type) {
	case client.PresenceSessionOK:
		orch = resolved
	default:
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	h := &hook{
		ctx:      ctx,
		input:    input,
		stdout:   stdout,
		cwd:      cwd,
		key:      orch.Key,
		orchDir:  orch.OrchDir,
		settings: orch.Settings,
		project:  util.ProjectRoot(os.Getenv, cwd),
		now:      now,
	}
	cliEvent := CliEvent(args)
	handlers := map[string]func() error{
		"pretooluse":       h.GateToolCall,
		"sessionstart":     h.ReportStart,
		"userpromptsubmit": h.ReportPrompt,
		"notification":     h.ReportNotification,
		"stop":             h.ReportStop,
		"stopfailure":      h.ReportStopFailure,
	}
	if handle, known := handlers[eventName(cliEvent, input)]; known {
		if err := handle(); err != nil {
			return err
		}
	}
	return h.ReportEvent(cliEvent)
}

// readTranscript reads a Claude transcript file to raw JSONL, or nil when there is no path or the file cannot be read.
func readTranscript(transcriptPath *string) *string {
	if transcriptPath == nil || *transcriptPath == "" {
		return nil
	}
	data, err := os.ReadFile(*transcriptPath)
	if err != nil {
		return nil
	}
	transcript := string(data)
	return &transcript
}

// readJsonStdin reads the hook payload Claude sends on stdin as a JSON object. Input that is no object, or no
// readable JSON, gives an empty payload.
func readJsonStdin(stdin io.Reader) hookPayload {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return payloadOf(newRecord())
	}
	var payload hookPayload
	if payload.UnmarshalJSON(data) != nil {
		return payloadOf(newRecord())
	}
	return payload
}

// CliEvent is the event the command was run for: its first argument that is no flag, or nil when there is none.
func CliEvent(args []string) *string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return &arg
		}
	}
	return nil
}

// eventName is the hook event that ran, lowercased and stripped to its letters. The command's argument names
// the event when it is given, and the payload's hook_event_name names it otherwise.
func eventName(argument *string, input hookPayload) string {
	name := ""
	if argument != nil {
		name = *argument
	} else if input.hookEvent.Set {
		name = input.hookEvent.Value
	}
	var kept strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' {
			kept.WriteRune(r)
		}
	}
	return kept.String()
}

// readOnlyLaunchEnv is the read-only env names of a launch that are set, with their values. orchd reads them at
// each tool call.
func readOnlyLaunchEnv() map[string]string {
	env := map[string]string{}
	for _, name := range []string{policy.ReadOnlyEnvName, policy.OutDirEnv} {
		if value, ok := os.LookupEnv(name); ok {
			env[name] = value
		}
	}
	return env
}

// reportText is a text field shortened to the report text cap, or nil when the field is absent or blank.
func (h *hook) reportText(value *string) *string {
	if value == nil {
		return nil
	}
	return text.TruncateStringOptional(*value, int(h.settings.Daemon.ReportTextChars))
}

// lastTextPatch sets the last text to a field shortened to the report text cap, and resets it when the field is
// absent or blank.
func (h *hook) lastTextPatch(value *string) orchd.Patch[string] {
	return orchd.PatchSetOrReset(h.reportText(value))
}

// usagePatches are a session's token totals and model calls as report fields, or fields that leave both as they are.
func usagePatches(usage *transcriptUsageTotals) (orchd.Patch[orchd.ReportedTokens], orchd.Patch[float64]) {
	if usage == nil {
		return orchd.PatchKeep[orchd.ReportedTokens](), orchd.PatchKeep[float64]()
	}
	return orchd.PatchSet(usage.Tokens), orchd.PatchSet(float64(usage.Turns))
}

// sessionStatus is a status patch that carries the session's references.
func (h *hook) sessionStatus() orchd.StatusPatch {
	return orchd.StatusPatch{
		SessionPath: orchd.PatchSetOrKeep(textPointer(h.input.transcriptPath)),
		SessionId:   orchd.PatchSetOrKeep(textPointer(h.input.sessionID)),
		Project:     orchd.PatchSet(h.project),
	}
}

// report sends one report to orchd and reports whether it accepted it.
func report[R any](h *hook, call wire.Call[R]) (bool, error) {
	return client.ReportOnce(h.ctx, h.orchDir, call, h.settings.Daemon.ReportTimeoutMS)
}

// reportStatus sends a status patch for this session.
func (h *hook) reportStatus(status orchd.StatusPatch) error {
	_, err := report(h, wire.ReportStatusCall(wire.ReportStatusParams{Key: h.key, Status: status}))
	return err
}

// GateToolCall asks orchd to rule on a PreToolUse call and prints what the ruling means to Claude.
func (h *hook) GateToolCall() error {
	call, ok := HookToolCall(h.input)
	if !ok {
		return nil
	}
	dir := h.cwd
	if h.input.cwd.Set {
		dir = h.input.cwd.Value
	}
	params, err := GateRequest(h.key, dir, readOnlyLaunchEnv(), call)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(time.Duration(h.settings.Daemon.RequestTimeoutMS) * time.Millisecond).UnixMilli()
	ruling, err := client.RequestUntilAnswered(h.ctx, h.orchDir, wire.ToolGateCall(params), deadline, h.settings.Daemon.RequestTimeoutMS, h.settings.Daemon.BridgeReconnectMS, func(orchd.ToolGateResult) bool { return true })
	if err != nil {
		return err
	}
	output, err := PreToolUseOutput(call, ruling)
	if err != nil || output == nil {
		return err
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(output); err != nil {
		return err
	}
	_, err = h.stdout.Write(bytes.TrimSuffix(encoded.Bytes(), []byte("\n")))
	return err
}

// ReportStart reports a new, resumed or cleared session as waiting for its first prompt. A compaction happens
// mid-run and keeps the state. The session can start before its spawn registers it, so the report waits for it.
func (h *hook) ReportStart() error {
	status := h.sessionStatus()
	if h.input.source != "compact" {
		idle := orchd.AgentStateIdle
		status.State = &idle
		status.FinishedAt = orchd.PatchReset[float64]()
		status.BlockedMessage = orchd.PatchReset[string]()
	}
	if h.input.model != nil {
		status.Model = orchd.PatchSet(*h.input.model)
	}
	params := orchd.ReportStatusRequest{Key: h.key, Status: status}
	_, err := client.ReportUntilAccepted(h.ctx, h.orchDir, client.Reporter{Key: h.key, Caller: identity.CallerCredential(os.Getenv)}, wire.ReportStatusCall(params), client.ReportTiming{
		TimeoutMs: h.settings.Daemon.ReportTimeoutMS,
		WaitMs:    h.settings.Timeouts.SpawnAttachMS,
		PollMs:    h.settings.Timeouts.SpawnAttachPollMS,
	})
	return err
}

// ReportPrompt reports each prompt Claude takes. orchd matches it to the delivery it typed by its echo.
func (h *hook) ReportPrompt() error {
	if !h.input.prompt.Set {
		return nil
	}
	_, err := report(h, wire.ReportPromptCall(wire.ReportPromptParams{Key: h.key, Prompt: h.input.prompt.Value}))
	return err
}

// ReportNotification reports a notification the hook's matcher passes, which waits on the human.
func (h *hook) ReportNotification() error {
	blocked := "Claude is waiting for input"
	if h.input.message.Set {
		blocked = h.input.message.Value
	}
	asking := orchd.AgentStateAsking
	status := h.sessionStatus()
	status.State = &asking
	status.BlockedMessage = orchd.PatchSet(blocked)
	return h.reportStatus(status)
}

// ReportStop reports how a turn ended. A turn that ends on a question waits for its answer, and work in flight
// wakes the session later, so neither ends the run. Every other turn end settles the run.
func (h *hook) ReportStop() error {
	transcript := readTranscript(textPointer(h.input.transcriptPath))
	usage := TranscriptUsage(transcript)
	final := textPointer(h.input.lastAssistant)
	if final == nil {
		final = shared.LastAssistantFromJsonl(transcript)
	}
	var question *string
	if final != nil {
		question = shared.TrailingQuestion(*final)
	}
	switch {
	case final != nil && question != nil:
		return h.ReportQuestion(*question, *final, usage)
	case StopWakesLater(h.input):
		working := orchd.AgentStateWorking
		status := h.sessionStatus()
		status.State = &working
		status.LastText = h.lastTextPatch(final)
		status.Tokens, status.Turns = usagePatches(usage)
		return h.reportStatus(status)
	default:
		return h.ReportDone(final, usage)
	}
}

// ReportQuestion records the question a turn ends on and marks the session as asking it.
func (h *hook) ReportQuestion(question, reply string, usage *transcriptUsageTotals) error {
	asked := text.Truncate(question, int(h.settings.Daemon.ReportTextChars))
	notice := orchd.AgentNotice{
		Notice:     orchd.AgentNoticeNoticeQuestion,
		AgentId:    h.key,
		QuestionId: util.RandomUUID(),
		Question:   asked,
		Options:    []orchd.QuestionOption{},
		AskedAt:    types.Millis(h.now()),
	}
	if _, err := report(h, wire.QuestionCall(notice)); err != nil {
		return err
	}
	asking := orchd.AgentStateAsking
	status := h.sessionStatus()
	status.State = &asking
	status.BlockedMessage = orchd.PatchSet(asked)
	status.LastText = orchd.PatchSetOrKeep(h.reportText(&reply))
	status.Tokens, status.Turns = usagePatches(usage)
	return h.reportStatus(status)
}

// ReportDone settles the run as done, with its final text as the result when there is one.
func (h *hook) ReportDone(reply *string, usage *transcriptUsageTotals) error {
	finishedAt := types.Millis(h.now())
	done := orchd.AgentStateDone
	status := h.sessionStatus()
	status.State = &done
	status.FinishedAt = orchd.PatchSet(finishedAt)
	status.BlockedMessage = orchd.PatchReset[string]()
	status.LastText = h.lastTextPatch(reply)
	status.Tokens, status.Turns = usagePatches(usage)
	if err := h.reportStatus(status); err != nil {
		return err
	}
	if reply == nil {
		return nil
	}
	result := orchd.ResultReport{
		Text:        *reply,
		SessionPath: orchd.PatchSetOrReset(textPointer(h.input.transcriptPath)),
		FinishedAt:  finishedAt,
	}
	result.Tokens, result.Turns = usagePatches(usage)
	_, err := report(h, wire.ReportResultCall(wire.ReportResultParams{Key: h.key, Result: result}))
	return err
}

// ReportStopFailure reports a turn Claude ended on an API error, with the error as the session's last error.
func (h *hook) ReportStopFailure() error {
	var parts []string
	for _, part := range []types.Null[string]{h.input.errorText, h.input.errorDetails} {
		if part.Set {
			parts = append(parts, part.Value)
		}
	}
	reason := strings.Join(parts, ": ")
	if reason == "" {
		reason = "Claude ended the turn on an API error"
	}
	failed := orchd.AgentStateError
	status := h.sessionStatus()
	status.State = &failed
	status.LastError = orchd.PatchSet(reason)
	status.LastText = h.lastTextPatch(textPointer(h.input.lastAssistant))
	status.FinishedAt = orchd.PatchSet(types.Millis(h.now()))
	return h.reportStatus(status)
}

// ReportEvent reports the hook event that ran, under the name the mod reports it by, with what its payload carries.
func (h *hook) ReportEvent(cliEvent *string) error {
	name := cliEvent
	if h.input.hookEvent.Set {
		event := h.input.hookEvent.Value
		name = &event
	}
	if name == nil {
		return nil
	}
	params := orchd.ReportHarnessEventRequest{Key: h.key, Events: []struct {
		Event   string `json:"event"`
		At      int64  `json:"at"`
		Summary string `json:"summary"`
	}{{
		Event:   classicEventPrefix + *name,
		At:      h.now().UnixMilli(),
		Summary: EventSummary(h.input.raw, int(h.settings.Daemon.HarnessEventChars)),
	}}}
	_, err := report(h, wire.ReportHarnessEventCall(params))
	return err
}

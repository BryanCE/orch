package claude

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"

	client "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// hook is one run of the hook command: the event's payload, the session that reports it, and the settings it
// reports with.
type hook struct {
	ctx            context.Context
	input          *Record
	stdout         io.Writer
	cwd            string
	key            string
	orchDir        types.OrchDir
	settings       types.OrchSettings
	transcriptPath *string
	sessionRefs    *Record
}

// RunHook runs the hook command for one event. args are the command's arguments, which name the event, and stdin
// carries the event's JSON payload. A session orch did not spawn reports nothing. Every other session's event is
// reported to orchd, and a tool call's ruling is printed on stdout for Claude Code to read.
func RunHook(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	input := ReadJsonStdin(stdin)
	session, err := client.ResolvePresenceSession(os.Getenv)
	if err != nil {
		return err
	}
	orch, isOrch := session.(client.PresenceSessionOK)
	if !isOrch {
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	rawPath := input.Get("transcript_path")
	if rawPath == nil {
		rawPath = input.Get("transcriptPath")
	}
	transcriptPath := text.TextValue(rawPath)
	rawSession := input.Get("session_id")
	if rawSession == nil {
		rawSession = input.Get("sessionId")
	}
	sessionRefs := NewRecord()
	if transcriptPath != nil {
		sessionRefs.Set("sessionPath", *transcriptPath)
	}
	if sessionID := text.TextValue(rawSession); sessionID != nil {
		sessionRefs.Set("sessionId", *sessionID)
	}
	sessionRefs.Set("project", util.ProjectRoot(os.Getenv, cwd))
	h := &hook{
		ctx:            ctx,
		input:          input,
		stdout:         stdout,
		cwd:            cwd,
		key:            orch.Key,
		orchDir:        orch.OrchDir,
		settings:       orch.Settings,
		transcriptPath: transcriptPath,
		sessionRefs:    sessionRefs,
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
	if handle, known := handlers[EventName(cliEvent, input)]; known {
		if err := handle(); err != nil {
			return err
		}
	}
	return h.ReportEvent(cliEvent)
}

// ReadTranscript reads a Claude transcript file to raw JSONL, or nil when there is no path or the file cannot be read.
func ReadTranscript(transcriptPath *string) *string {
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

// ReadJsonStdin reads the hook payload Claude sends on stdin as a JSON object. Input that is no object, or no
// readable JSON, gives an empty object.
func ReadJsonStdin(stdin io.Reader) *Record {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return NewRecord()
	}
	value, err := schema.Decode(data)
	if err != nil {
		return NewRecord()
	}
	if record, ok := fromValue(value).(*Record); ok {
		return record
	}
	return NewRecord()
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

// EventName is the hook event that ran, lowercased and stripped to its letters. The command's argument names
// the event when it is given, and the payload's hook_event_name names it otherwise.
func EventName(argument *string, input *Record) string {
	name := ""
	if argument != nil {
		name = *argument
	} else if hookEvent := text.TextValue(input.Get("hook_event_name")); hookEvent != nil {
		name = *hookEvent
	}
	var kept strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' {
			kept.WriteRune(r)
		}
	}
	return kept.String()
}

// ModelValue is the model a payload names, as provider and id, or nil when it names none. A model given as a
// string is an anthropic model; a model given as an object carries its own provider, which defaults to anthropic.
func ModelValue(input *Record) *Record {
	model := input.Get("model")
	if model == nil {
		model = input.Get("model_id")
	}
	if model == nil {
		model = input.Get("modelId")
	}
	if id := text.TextValue(model); id != nil {
		return modelRef("anthropic", *id)
	}
	ref, ok := model.(*Record)
	if !ok {
		return nil
	}
	id, ok := ref.Get("id").(string)
	if !ok {
		return nil
	}
	provider, ok := ref.Get("provider").(string)
	if !ok {
		provider = "anthropic"
	}
	return modelRef(provider, id)
}

// modelRef is a model's provider and id as a record.
func modelRef(provider, id string) *Record {
	ref := NewRecord()
	ref.Set("provider", provider)
	ref.Set("id", id)
	return ref
}

// ReadOnlyLaunchEnv is the read-only env names of a launch that are set, with their values. orchd reads them at
// each tool call.
func ReadOnlyLaunchEnv() map[string]string {
	env := map[string]string{}
	for _, name := range []string{policy.ReadOnlyEnvName, policy.OutDirEnv} {
		if value, ok := os.LookupEnv(name); ok {
			env[name] = value
		}
	}
	return env
}

// truncatedText is a text field shortened to the report text cap, or nil when the field is absent or blank.
func (h *hook) truncatedText(value *string) *string {
	if value == nil {
		return nil
	}
	return text.TruncateOptional(*value, int(h.settings.Daemon.ReportTextChars))
}

// truncatedOrNull is a text field shortened to the report text cap, or null when the field is absent or blank.
func (h *hook) truncatedOrNull(value *string) any {
	if shortened := h.truncatedText(value); shortened != nil {
		return *shortened
	}
	return nil
}

// usageFields is a session's token totals and model calls as status fields, or no fields when there are none.
func usageFields(usage *TranscriptUsageTotals) *Record {
	fields := NewRecord()
	if usage == nil {
		return fields
	}
	tokens := NewRecord()
	tokens.Set("input", usage.Tokens.Input)
	tokens.Set("output", usage.Tokens.Output)
	tokens.Set("cacheRead", usage.Tokens.CacheRead)
	tokens.Set("cacheWrite", usage.Tokens.CacheWrite)
	fields.Set("tokens", tokens)
	fields.Set("turns", usage.Turns)
	return fields
}

// report sends one report to orchd and reports whether it accepted it.
func (h *hook) report(method client.ReportMethod, params *Record) (bool, error) {
	return client.ReportOnce(h.ctx, h.orchDir, method, params, h.settings.Daemon.ReportTimeoutMS)
}

// reportStatus sends a status patch for this session, with its session references.
func (h *hook) reportStatus(status *Record) error {
	params := NewRecord()
	params.Set("key", h.key)
	params.Set("status", Spread(h.sessionRefs, status))
	_, err := h.report(client.ReportMethodReportStatus, params)
	return err
}

// GateToolCall asks orchd to rule on a PreToolUse call and prints what the ruling means to Claude.
func (h *hook) GateToolCall() error {
	call, ok := HookToolCall(h.input)
	if !ok {
		return nil
	}
	dir := h.cwd
	if given := text.TextValue(h.input.Get("cwd")); given != nil {
		dir = *given
	}
	params := GateRequest(h.key, dir, ReadOnlyLaunchEnv(), call)
	raw, err := client.RequestOnce(h.ctx, h.orchDir, "tool-gate", params, h.settings.Daemon.RequestTimeoutMS)
	if err != nil && !errors.Is(err, client.ErrNoAnswer) {
		return err
	}
	var ruling *orchd.ToolGateResult
	if err == nil {
		var answer orchd.ToolGateResult
		if err := json.Unmarshal(raw, &answer); err != nil {
			return err
		}
		ruling = &answer
	}
	output, err := PreToolUseOutput(call, ruling)
	if err != nil {
		return err
	}
	if output == nil {
		return nil
	}
	encoded, err := Stringify(output)
	if err != nil {
		return err
	}
	_, err = io.WriteString(h.stdout, encoded)
	return err
}

// ReportStart reports a new, resumed or cleared session as waiting for its first prompt. A compaction happens
// mid-run and keeps the state. The session can start before its spawn registers it, so the report waits for it.
func (h *hook) ReportStart() error {
	waiting := NewRecord()
	if source, _ := h.input.Get("source").(string); source != "compact" {
		waiting.Set("state", "idle")
		waiting.Set("finishedAt", nil)
		waiting.Set("blockedMessage", nil)
	}
	model := NewRecord()
	if value := ModelValue(h.input); value != nil {
		model.Set("model", value)
	}
	params := NewRecord()
	params.Set("key", h.key)
	params.Set("status", Spread(h.sessionRefs, waiting, model))
	_, err := client.ReportUntilAccepted(h.ctx, h.orchDir, client.Reporter{Key: h.key, Caller: identity.CallerCredential(os.Getenv)}, client.ReportMethodReportStatus, params, client.ReportTiming{
		TimeoutMs: h.settings.Daemon.ReportTimeoutMS,
		WaitMs:    h.settings.Timeouts.SpawnAttachMS,
		PollMs:    h.settings.Timeouts.SpawnAttachPollMS,
	})
	return err
}

// ReportPrompt reports each prompt Claude takes. orchd matches it to the delivery it typed by its echo.
func (h *hook) ReportPrompt() error {
	prompt := text.TextValue(h.input.Get("prompt"))
	if prompt == nil {
		return nil
	}
	params := NewRecord()
	params.Set("key", h.key)
	params.Set("prompt", *prompt)
	params.Set("delivery", nil)
	_, err := h.report(client.ReportMethodReportPrompt, params)
	return err
}

// ReportNotification reports a notification the hook's matcher passes, which waits on the human.
func (h *hook) ReportNotification() error {
	blocked := "Claude is waiting for input"
	if message := text.TextValue(h.input.Get("message")); message != nil {
		blocked = *message
	}
	status := NewRecord()
	status.Set("state", "asking")
	status.Set("blockedMessage", blocked)
	return h.reportStatus(status)
}

// ReportStop reports how a turn ended. A turn that ends on a question waits for its answer, and work in flight
// wakes the session later, so neither ends the run. Every other turn end settles the run.
func (h *hook) ReportStop() error {
	transcript := ReadTranscript(h.transcriptPath)
	usage := TranscriptUsage(transcript)
	final := text.TextValue(h.input.Get("last_assistant_message"))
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
		status := NewRecord()
		status.Set("state", "working")
		status.Set("lastText", h.truncatedOrNull(final))
		return h.reportStatus(Spread(status, usageFields(usage)))
	default:
		return h.ReportDone(final, usage)
	}
}

// ReportQuestion records the question a turn ends on and marks the session as asking it.
func (h *hook) ReportQuestion(question, reply string, usage *TranscriptUsageTotals) error {
	asked := text.Truncate(question, int(h.settings.Daemon.ReportTextChars))
	notice := NewRecord()
	notice.Set("notice", "question")
	notice.Set("agentId", h.key)
	notice.Set("questionId", util.RandomUUID())
	notice.Set("question", asked)
	notice.Set("options", []any{})
	notice.Set("askedAt", time.Now().UnixMilli())
	if _, err := h.report(client.ReportMethodQuestion, notice); err != nil {
		return err
	}
	status := NewRecord()
	status.Set("state", "asking")
	status.Set("blockedMessage", asked)
	if last := h.truncatedText(&reply); last != nil {
		status.Set("lastText", *last)
	}
	return h.reportStatus(Spread(status, usageFields(usage)))
}

// ReportDone settles the run as done, with its final text as the result when there is one.
func (h *hook) ReportDone(reply *string, usage *TranscriptUsageTotals) error {
	finishedAt := time.Now().UnixMilli()
	status := NewRecord()
	status.Set("state", "done")
	status.Set("finishedAt", finishedAt)
	status.Set("blockedMessage", nil)
	status.Set("lastText", h.truncatedOrNull(reply))
	if err := h.reportStatus(Spread(status, usageFields(usage))); err != nil {
		return err
	}
	if reply == nil {
		return nil
	}
	result := NewRecord()
	result.Set("text", *reply)
	if h.transcriptPath != nil {
		result.Set("sessionPath", *h.transcriptPath)
	} else {
		result.Set("sessionPath", nil)
	}
	result.Set("finishedAt", finishedAt)
	params := NewRecord()
	params.Set("key", h.key)
	params.Set("result", Spread(result, usageFields(usage)))
	_, err := h.report(client.ReportMethodReportResult, params)
	return err
}

// ReportStopFailure reports a turn Claude ended on an API error, with the error as the session's last error.
func (h *hook) ReportStopFailure() error {
	var parts []string
	for _, part := range []*string{text.TextValue(h.input.Get("error")), text.TextValue(h.input.Get("error_details"))} {
		if part != nil {
			parts = append(parts, *part)
		}
	}
	reason := strings.Join(parts, ": ")
	if reason == "" {
		reason = "Claude ended the turn on an API error"
	}
	status := NewRecord()
	status.Set("state", "error")
	status.Set("lastError", reason)
	status.Set("lastText", h.truncatedOrNull(text.TextValue(h.input.Get("last_assistant_message"))))
	status.Set("finishedAt", time.Now().UnixMilli())
	return h.reportStatus(status)
}

// ReportEvent reports the hook event that ran, under the name the mod reports it by, with what its payload carries.
func (h *hook) ReportEvent(cliEvent *string) error {
	name := text.TextValue(h.input.Get("hook_event_name"))
	if name == nil {
		name = cliEvent
	}
	if name == nil {
		return nil
	}
	event := NewRecord()
	event.Set("event", ClassicEventPrefix+*name)
	event.Set("at", time.Now().UnixMilli())
	event.Set("summary", EventSummary(h.input, int(h.settings.Daemon.HarnessEventChars)))
	params := NewRecord()
	params.Set("key", h.key)
	params.Set("events", []any{event})
	_, err := h.report(client.ReportMethodReportHarnessEvent, params)
	return err
}

// Package codex parses Codex's JSONL output and native transcripts.
package codex

import (
	"encoding/json"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CodexResultExtractionInput is input to Codex's final-result extractor.
type CodexResultExtractionInput struct {
	Output                *string `json:"output,omitempty"`
	SessionPath           *string `json:"sessionPath,omitempty"`
	LastMessagePath       *string `json:"lastMessagePath,omitempty"`
	OutputLastMessagePath *string `json:"outputLastMessagePath,omitempty"`
}

// codex_turn_complete is Codex's notify event emitted after an agent turn settles.
const codex_turn_complete = "agent-turn-complete"

// codex_state_fallback_marker marks state inferred from process/session heuristics.
const codex_state_fallback_marker = "stateFallback"

var completionEvents = map[string]struct{}{
	codex_turn_complete: {}, "agent_turn_complete": {}, "turn.completed": {}, "turn-complete": {}, "turn_complete": {},
}
var permissionEvents = map[string]struct{}{"PermissionRequest": {}, "permission-request": {}, "permission_request": {}}

// record is one Codex event or transcript line, read one time. Each key that names the event, nests a record
// or carries text is a field; every other key is left out.
type record struct {
	name       string
	typ        *string
	itemType   *string
	role       *string
	content    json.RawMessage
	text       json.RawMessage
	notifyText *string
	payload    *record
	event      *record
	notify     *record
	data       *record
	item       *record
	message    *record
}

var eventNameKeys = []string{"type", "event", "event_type", "hook_event_name", "name"}
var notifyTextKeys = []string{"last-assistant-message", "lastAssistantMessage", "last_assistant_message"}

// decodeRecord reads a JSON object as a record, or nil when the JSON is no object.
func decodeRecord(raw json.RawMessage) *record {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil
	}
	found := &record{
		typ:      stringField(fields["type"]),
		itemType: stringField(fields["item_type"]),
		role:     stringField(fields["role"]),
		content:  presentField(fields["content"]),
		text:     presentField(fields["text"]),
		payload:  decodeRecord(fields["payload"]),
		event:    decodeRecord(fields["event"]),
		notify:   decodeRecord(fields["notify"]),
		data:     decodeRecord(fields["data"]),
		item:     decodeRecord(fields["item"]),
		message:  decodeRecord(fields["message"]),
	}
	for _, key := range eventNameKeys {
		if name := stringField(fields[key]); name != nil {
			found.name = *name
			break
		}
	}
	for _, key := range notifyTextKeys {
		if found.notifyText = text.TextValue(stringValue(fields[key])); found.notifyText != nil {
			break
		}
	}
	return found
}

// stringField is the string a JSON value holds, or nil when it holds none.
func stringField(raw json.RawMessage) *string {
	var field *string
	if json.Unmarshal(raw, &field) != nil {
		return nil
	}
	return field
}

func stringValue(raw json.RawMessage) string {
	if field := stringField(raw); field != nil {
		return *field
	}
	return ""
}

// presentField is a JSON value, or nil when the key is absent or null.
func presentField(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return raw
}

// firstPresent is the first JSON value that is present, as the TypeScript nullish chain reads them.
func firstPresent(values ...json.RawMessage) json.RawMessage {
	for _, raw := range values {
		if raw != nil {
			return raw
		}
	}
	return nil
}

// nested lists the records a record nests under its payload keys.
func (r *record) nested() []*record {
	var found []*record
	for _, child := range []*record{r.payload, r.event, r.notify, r.data, r.item, r.message} {
		if child != nil {
			found = append(found, child)
		}
	}
	return found
}

// parseRecords reads the whole output as one JSON value, then each JSONL line that is a record.
func parseRecords(output *string) []*record {
	if output == nil || js.Trim(*output) == "" {
		return nil
	}
	var records []*record
	var whole json.RawMessage
	if json.Unmarshal([]byte(js.Trim(*output)), &whole) == nil {
		records = appendRecords(records, whole)
	}
	shared.VisitJsonlLines(*output, func(line []byte) {
		if parsed := decodeRecord(line); parsed != nil {
			records = append(records, parsed)
		}
	})
	return records
}

// appendRecords adds a parsed value to records: a record as it is, or each record of an array.
func appendRecords(records []*record, whole json.RawMessage) []*record {
	if parsed := decodeRecord(whole); parsed != nil {
		return append(records, parsed)
	}
	var list []json.RawMessage
	if json.Unmarshal(whole, &list) != nil {
		return records
	}
	for _, each := range list {
		if parsed := decodeRecord(each); parsed != nil {
			records = append(records, parsed)
		}
	}
	return records
}

// hasEvent reports whether a record, or a record nested in it, names one of the events.
func (r *record) hasEvent(events map[string]struct{}) bool {
	if _, ok := events[r.name]; ok {
		return true
	}
	for _, nested := range r.nested() {
		if nested.hasEvent(events) {
			return true
		}
	}
	return false
}

// notifyReply is the final assistant field of a notify payload, found directly or in a nested record.
func (r *record) notifyReply() *string {
	if r.notifyText != nil {
		return r.notifyText
	}
	for _, nested := range r.nested() {
		if reply := nested.notifyReply(); reply != nil {
			return reply
		}
	}
	return nil
}

func (r *record) hasAssistantRole() bool {
	for _, holder := range []*record{r, r.message, r.payload} {
		if holder != nil && holder.role != nil && *holder.role == "assistant" {
			return true
		}
	}
	return false
}

// roleAssistantText is the content of a record whose role, or its message's or payload's role, is assistant.
func (r *record) roleAssistantText() *string {
	if !r.hasAssistantRole() {
		return nil
	}
	return shared.ContentText(firstPresent(r.content, r.message.contentOrNil(), r.payload.contentOrNil(), r.text))
}

// itemAssistantText is the content of an item whose type is an assistant message type.
func (r *record) itemAssistantText() *string {
	var itemType string
	switch {
	case r.item != nil && r.item.typ != nil:
		itemType = *r.item.typ
	case r.itemType != nil:
		itemType = *r.itemType
	}
	switch itemType {
	case "agent_message", "assistant_message", "output_text", "message":
		return shared.ContentText(firstPresent(r.item.contentOrNil(), r.item.textOrNil(), r.content, r.text))
	}
	return nil
}

func (r *record) contentOrNil() json.RawMessage {
	if r == nil {
		return nil
	}
	return r.content
}

func (r *record) textOrNil() json.RawMessage {
	if r == nil {
		return nil
	}
	return r.text
}

// assistantText extracts assistant text from Codex's public JSONL stream or native transcript.
func (r *record) assistantText() *string {
	if reply := r.roleAssistantText(); reply != nil {
		return reply
	}
	if reply := r.itemAssistantText(); reply != nil {
		return reply
	}
	for _, nested := range r.nested() {
		if reply := nested.assistantText(); reply != nil {
			return reply
		}
	}
	return nil
}

// readTextFile is the non-blank trimmed content of a file, or nil when the path is unset or unreadable.
func readTextFile(path *string) *string {
	if path == nil || *path == "" {
		return nil
	}
	data, err := os.ReadFile(*path)
	if err != nil {
		return nil
	}
	return text.TextValue(string(data))
}

// transcriptResult is the last notify or assistant text in a native JSONL transcript file.
func transcriptResult(path *string) *string {
	raw := readTextFile(path)
	if raw == nil {
		return nil
	}
	var last *string
	shared.VisitJsonlLines(*raw, func(line []byte) {
		parsed := decodeRecord(line)
		if parsed == nil {
			return
		}
		if notify := parsed.notifyReply(); notify != nil {
			last = notify
		}
		if assistant := parsed.assistantText(); assistant != nil {
			last = assistant
		}
	})
	return last
}

// DetectCodexState detects a coarse state from Codex output and process signals.
func DetectCodexState(input types.StateDetectionInput) orchd.AgentState {
	records := parseRecords(input.Output)
	for _, record := range records {
		if record.hasEvent(permissionEvents) {
			return orchd.AgentStateBlocked
		}
	}
	if input.Signal != nil && *input.Signal != "" || input.ExitCode != nil && *input.ExitCode != 0 {
		return orchd.AgentStateError
	}
	for _, record := range records {
		if record.hasEvent(completionEvents) {
			if input.ExitCode != nil && *input.ExitCode == 0 {
				return orchd.AgentStateDone
			}
			return orchd.AgentStateIdle
		}
	}
	if input.ExitCode != nil && *input.ExitCode == 0 {
		return orchd.AgentStateDone
	}
	return orchd.AgentStateWorking
}

// ExtractCodexResult reads the final result from notify output, an output file, or a transcript.
func ExtractCodexResult(input CodexResultExtractionInput) *string {
	records := parseRecords(input.Output)
	for index := len(records) - 1; index >= 0; index-- {
		if value := records[index].notifyReply(); value != nil {
			return value
		}
	}
	lastMessage := input.LastMessagePath
	if lastMessage == nil {
		lastMessage = input.OutputLastMessagePath
	}
	if value := readTextFile(lastMessage); value != nil {
		return value
	}
	for index := len(records) - 1; index >= 0; index-- {
		if value := records[index].assistantText(); value != nil {
			return value
		}
	}
	return transcriptResult(input.SessionPath)
}

// ReadCodexSessionView reads and parses a headless Codex session log.
func ReadCodexSessionView(sessionPath *string) *orchd.SessionView {
	output := readTextFile(sessionPath)
	if output == nil {
		return nil
	}
	state := DetectCodexState(types.StateDetectionInput{Output: output})
	lastText := ExtractCodexResult(CodexResultExtractionInput{Output: output})
	return &orchd.SessionView{State: &state, LastText: lastText}
}

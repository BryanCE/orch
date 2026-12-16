// Package codex parses Codex's JSONL output and native transcripts.
package codex

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CodexResultExtractionInput is input to Codex's final-result extractor.
type CodexResultExtractionInput struct {
	Output                orchd.Optional[string] `json:"output,omitzero"`
	SessionPath           orchd.Optional[string] `json:"sessionPath,omitzero"`
	LastMessagePath       orchd.Optional[string] `json:"lastMessagePath,omitzero"`
	OutputLastMessagePath orchd.Optional[string] `json:"outputLastMessagePath,omitzero"`
}

// codex_turn_complete is Codex's notify event emitted after an agent turn settles.
const codex_turn_complete = "agent-turn-complete"

func isPermissionEvent(name string) bool {
	switch name {
	case "PermissionRequest", "permission-request", "permission_request":
		return true
	default:
		return false
	}
}

func isCompletionEvent(name string) bool {
	switch name {
	case codex_turn_complete, "agent_turn_complete", "turn.completed", "turn-complete", "turn_complete":
		return true
	default:
		return false
	}
}

// record is one Codex event or transcript line, read one time. Each key that names the event, nests a record
// or carries text is a field; every other key is left out.
type record struct {
	name       string
	typ        orchd.Optional[string]
	itemType   orchd.Optional[string]
	role       orchd.Optional[string]
	content    json.RawMessage
	text       json.RawMessage
	notifyText orchd.Optional[string]
	payload    *record
	event      *record
	notify     *record
	data       *record
	item       *record
	message    *record
}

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
	for _, key := range []string{"type", "event", "event_type", "hook_event_name", "name"} {
		if name := stringField(fields[key]); name.Set {
			found.name = name.Value
			break
		}
	}
	for _, key := range []string{"last-assistant-message", "lastAssistantMessage", "last_assistant_message"} {
		if found.notifyText = text.TextString(stringValue(fields[key])); found.notifyText.Set {
			break
		}
	}
	return found
}

// stringField is the string a JSON value holds, or absent when it holds none.
func stringField(raw json.RawMessage) orchd.Optional[string] {
	var field *string
	if json.Unmarshal(raw, &field) != nil || field == nil {
		return orchd.Optional[string]{}
	}
	return orchd.Some(*field)
}

func stringValue(raw json.RawMessage) string {
	return stringField(raw).Value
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
func parseRecords(output orchd.Optional[string]) []*record {
	if js.Trim(output.Value) == "" {
		return nil
	}
	var records []*record
	var whole json.RawMessage
	if json.Unmarshal([]byte(js.Trim(output.Value)), &whole) == nil {
		records = appendRecords(records, whole)
	}
	shared.VisitJsonlLines(output.Value, func(line []byte) {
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
func (r *record) hasEvent(matches func(string) bool) bool {
	if matches(r.name) {
		return true
	}
	for _, nested := range r.nested() {
		if nested.hasEvent(matches) {
			return true
		}
	}
	return false
}

// notifyReply is the final assistant field of a notify payload, found directly or in a nested record.
func (r *record) notifyReply() orchd.Optional[string] {
	if r.notifyText.Set {
		return r.notifyText
	}
	for _, nested := range r.nested() {
		if reply := nested.notifyReply(); reply.Set {
			return reply
		}
	}
	return orchd.Optional[string]{}
}

func (r *record) hasAssistantRole() bool {
	for _, holder := range []*record{r, r.message, r.payload} {
		if holder != nil && holder.role.Set && holder.role.Value == "assistant" {
			return true
		}
	}
	return false
}

// roleAssistantText is the content of a record whose role, or its message's or payload's role, is assistant.
func (r *record) roleAssistantText() orchd.Optional[string] {
	if !r.hasAssistantRole() {
		return orchd.Optional[string]{}
	}
	return shared.ContentText(firstPresent(r.content, r.message.contentOrNil(), r.payload.contentOrNil(), r.text))
}

// itemAssistantText is the content of an item whose type is an assistant message type.
func (r *record) itemAssistantText() orchd.Optional[string] {
	var itemType string
	switch {
	case r.item != nil && r.item.typ.Set:
		itemType = r.item.typ.Value
	case r.itemType.Set:
		itemType = r.itemType.Value
	}
	switch itemType {
	case "agent_message", "assistant_message", "output_text", "message":
		return shared.ContentText(firstPresent(r.item.contentOrNil(), r.item.textOrNil(), r.content, r.text))
	}
	return orchd.Optional[string]{}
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
func (r *record) assistantText() orchd.Optional[string] {
	if reply := r.roleAssistantText(); reply.Set {
		return reply
	}
	if reply := r.itemAssistantText(); reply.Set {
		return reply
	}
	for _, nested := range r.nested() {
		if reply := nested.assistantText(); reply.Set {
			return reply
		}
	}
	return orchd.Optional[string]{}
}

// readTextFile is the non-blank trimmed content of a file, or absent when the path is unset or unreadable.
func readTextFile(path orchd.Optional[string]) orchd.Optional[string] {
	return text.TextString(shared.FileText(path).Value)
}

// transcriptResult is the last notify or assistant text in a native JSONL transcript file.
func transcriptResult(path orchd.Optional[string]) orchd.Optional[string] {
	raw := readTextFile(path)
	if !raw.Set {
		return orchd.Optional[string]{}
	}
	var last orchd.Optional[string]
	shared.VisitJsonlLines(raw.Value, func(line []byte) {
		parsed := decodeRecord(line)
		if parsed == nil {
			return
		}
		if notify := parsed.notifyReply(); notify.Set {
			last = notify
		}
		if assistant := parsed.assistantText(); assistant.Set {
			last = assistant
		}
	})
	return last
}

// DetectCodexState detects a coarse state from Codex output and process signals.
func DetectCodexState(input types.StateDetectionInput) orchd.AgentState {
	records := parseRecords(input.Output)
	if anyRecordHas(records, isPermissionEvent) {
		return orchd.AgentStateBlocked
	}
	if codexProcessFailed(input) {
		return orchd.AgentStateError
	}
	exitedClean := input.ExitCode.Set && input.ExitCode.Value == 0
	if anyRecordHas(records, isCompletionEvent) {
		if exitedClean {
			return orchd.AgentStateDone
		}
		return orchd.AgentStateIdle
	}
	if exitedClean {
		return orchd.AgentStateDone
	}
	return orchd.AgentStateWorking
}

// anyRecordHas reports whether any record has an event that matches.
func anyRecordHas(records []*record, matches func(string) bool) bool {
	for _, item := range records {
		if item.hasEvent(matches) {
			return true
		}
	}
	return false
}

// codexProcessFailed reports whether the Codex process was ended by a signal or exited non-zero.
func codexProcessFailed(input types.StateDetectionInput) bool {
	signaled := input.Signal.Set && input.Signal.Value != ""
	exitFailed := input.ExitCode.Set && input.ExitCode.Value != 0
	return signaled || exitFailed
}

// ExtractCodexResult reads the final result from notify output, an output file, or a transcript.
func ExtractCodexResult(input CodexResultExtractionInput) orchd.Optional[string] {
	records := parseRecords(input.Output)
	for index := len(records) - 1; index >= 0; index-- {
		if value := records[index].notifyReply(); value.Set {
			return value
		}
	}
	lastMessage := input.LastMessagePath
	if !lastMessage.Set {
		lastMessage = input.OutputLastMessagePath
	}
	if value := readTextFile(lastMessage); value.Set {
		return value
	}
	for index := len(records) - 1; index >= 0; index-- {
		if value := records[index].assistantText(); value.Set {
			return value
		}
	}
	return transcriptResult(input.SessionPath)
}

// ReadCodexSessionView reads and parses a headless Codex session log.
func ReadCodexSessionView(sessionPath orchd.Optional[string]) *orchd.SessionView {
	output := readTextFile(sessionPath)
	if !output.Set {
		return nil
	}
	view := orchd.SessionView{State: DetectCodexState(types.StateDetectionInput{Output: output})}
	if lastText := ExtractCodexResult(CodexResultExtractionInput{Output: output}); lastText.Set {
		view.LastText = lastText.Value
	}
	return &view
}

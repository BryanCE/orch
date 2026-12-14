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

// CODEX_TURN_COMPLETE is Codex's notify event emitted after an agent turn settles.
const CODEX_TURN_COMPLETE = "agent-turn-complete"

// CODEX_STATE_FALLBACK_MARKER marks state inferred from process/session heuristics.
const CODEX_STATE_FALLBACK_MARKER = "stateFallback"

var completionEvents = map[string]struct{}{
	CODEX_TURN_COMPLETE: {}, "agent_turn_complete": {}, "turn.completed": {}, "turn-complete": {}, "turn_complete": {},
}
var permissionEvents = map[string]struct{}{"PermissionRequest": {}, "permission-request": {}, "permission_request": {}}

// appendRecords adds a parsed value to records: a record as it is, or each record of an array.
func appendRecords(records []map[string]any, value any) []map[string]any {
	switch item := value.(type) {
	case map[string]any:
		return append(records, item)
	case []any:
		for _, nested := range item {
			if record, ok := nested.(map[string]any); ok {
				records = append(records, record)
			}
		}
	}
	return records
}

// parseRecords reads the whole output as one JSON value, then each JSONL line that is a record.
func parseRecords(output *string) []map[string]any {
	if output == nil || js.Trim(*output) == "" {
		return nil
	}
	var records []map[string]any
	var whole any
	if json.Unmarshal([]byte(js.Trim(*output)), &whole) == nil {
		records = appendRecords(records, whole)
	}
	shared.VisitJsonlValues(*output, func(value any) {
		if record, ok := value.(map[string]any); ok {
			records = append(records, record)
		}
	})
	return records
}

// eventName is the first string among the event-name keys of a record.
func eventName(record map[string]any) string {
	for _, key := range []string{"type", "event", "event_type", "hook_event_name", "name"} {
		if value, ok := record[key].(string); ok {
			return value
		}
	}
	return ""
}

// nestedRecords lists the records a record nests under its payload keys.
func nestedRecords(record map[string]any) []map[string]any {
	var result []map[string]any
	for _, key := range []string{"payload", "event", "notify", "data", "item", "message"} {
		if value, ok := record[key].(map[string]any); ok {
			result = append(result, value)
		}
	}
	return result
}

// hasEvent reports whether a record, or a record nested in it, names one of the events.
func hasEvent(record map[string]any, events map[string]struct{}) bool {
	if _, ok := events[eventName(record)]; ok {
		return true
	}
	for _, nested := range nestedRecords(record) {
		if hasEvent(nested, events) {
			return true
		}
	}
	return false
}

// firstNonNil is the first value that is not nil, as the TypeScript nullish chain reads them.
func firstNonNil(values ...any) any {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

// notifyText is the final assistant field of a notify payload, found directly or in a nested record.
func notifyText(record map[string]any) *string {
	for _, key := range []string{"last-assistant-message", "lastAssistantMessage", "last_assistant_message"} {
		if value := text.TextValue(record[key]); value != nil {
			return value
		}
	}
	for _, nested := range nestedRecords(record) {
		if value := notifyText(nested); value != nil {
			return value
		}
	}
	return nil
}

// codexRoleAssistantText is the content of a record whose role, or its message's or payload's role, is assistant.
func codexRoleAssistantText(record map[string]any, role any, message map[string]any, payload map[string]any) *string {
	if role == "assistant" || message["role"] == "assistant" || payload["role"] == "assistant" {
		return shared.ContentText(firstNonNil(record["content"], message["content"], payload["content"], record["text"]))
	}
	return nil
}

// codexItemAssistantText is the content of an item whose type is an assistant message type.
func codexItemAssistantText(record map[string]any, item map[string]any, itemType string) *string {
	switch itemType {
	case "agent_message", "assistant_message", "output_text", "message":
		return shared.ContentText(firstNonNil(item["content"], item["text"], record["content"], record["text"]))
	}
	return nil
}

// nestedCodexAssistantText is the first assistant text found in a record's nested records.
func nestedCodexAssistantText(record map[string]any) *string {
	for _, nested := range nestedRecords(record) {
		if value := assistantText(nested); value != nil {
			return value
		}
	}
	return nil
}

// assistantText extracts assistant text from Codex's public JSONL stream or native transcript.
func assistantText(record map[string]any) *string {
	message, _ := record["message"].(map[string]any)
	item, _ := record["item"].(map[string]any)
	payload, _ := record["payload"].(map[string]any)
	itemType := ""
	if value, ok := item["type"].(string); ok {
		itemType = value
	} else if value, ok := record["item_type"].(string); ok {
		itemType = value
	}
	if value := codexRoleAssistantText(record, record["role"], message, payload); value != nil {
		return value
	}
	if value := codexItemAssistantText(record, item, itemType); value != nil {
		return value
	}
	return nestedCodexAssistantText(record)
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
	shared.VisitJsonlValues(*raw, func(value any) {
		record, ok := value.(map[string]any)
		if !ok {
			return
		}
		if notify := notifyText(record); notify != nil {
			last = notify
		}
		if assistant := assistantText(record); assistant != nil {
			last = assistant
		}
	})
	return last
}

// CodexStateFallback reports whether the state relies on a process/session heuristic.
func CodexStateFallback(input types.StateDetectionInput) bool {
	for _, record := range parseRecords(input.Output) {
		if hasEvent(record, completionEvents) || hasEvent(record, permissionEvents) {
			return false
		}
	}
	return true
}

// DetectCodexState detects a coarse state from Codex output and process signals.
func DetectCodexState(input types.StateDetectionInput) orchd.AgentState {
	records := parseRecords(input.Output)
	for _, record := range records {
		if hasEvent(record, permissionEvents) {
			return orchd.AgentStateBlocked
		}
	}
	if input.Signal != nil && *input.Signal != "" || input.ExitCode != nil && *input.ExitCode != 0 {
		return orchd.AgentStateError
	}
	for _, record := range records {
		if hasEvent(record, completionEvents) {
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
		if value := notifyText(records[index]); value != nil {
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
		if value := assistantText(records[index]); value != nil {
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

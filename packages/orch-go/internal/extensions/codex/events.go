// Package codex parses Codex's JSONL output and native transcripts.
package codex

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CodexResultExtractionInput is input to Codex's final-result extractor.
type CodexResultExtractionInput struct {
	Output                 *string `json:"output,omitempty"`
	SessionPath            *string `json:"sessionPath,omitempty"`
	LastMessagePath        *string `json:"lastMessagePath,omitempty"`
	OutputLastMessagePath  *string `json:"outputLastMessagePath,omitempty"`
}

// CODEX_TURN_COMPLETE is Codex's notify event emitted after an agent turn settles.
const CODEX_TURN_COMPLETE = "agent-turn-complete"

// CODEX_STATE_FALLBACK_MARKER marks state inferred from process/session heuristics.
const CODEX_STATE_FALLBACK_MARKER = "stateFallback"

var completionEvents = map[string]struct{}{
	CODEX_TURN_COMPLETE: {}, "agent_turn_complete": {}, "turn.completed": {}, "turn-complete": {}, "turn_complete": {},
}
var permissionEvents = map[string]struct{}{"PermissionRequest": {}, "permission-request": {}, "permission_request": {}}

func parseRecords(output *string) []map[string]any {
	if output == nil || strings.TrimSpace(*output) == "" {
		return nil
	}
	var records []map[string]any
	appendValue := func(value any) {
		switch item := value.(type) {
		case map[string]any:
			records = append(records, item)
		case []any:
			for _, nested := range item {
				if record, ok := nested.(map[string]any); ok {
					records = append(records, record)
				}
			}
		}
	}
	var whole any
	if json.Unmarshal([]byte(strings.TrimSpace(*output)), &whole) == nil {
		appendValue(whole)
	}
	for _, line := range strings.Split(*output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		var value any
		if json.Unmarshal([]byte(line), &value) == nil {
			if record, ok := value.(map[string]any); ok {
				records = append(records, record)
			}
		}
	}
	return records
}

func eventName(record map[string]any) string {
	for _, key := range []string{"type", "event", "event_type", "hook_event_name", "name"} {
		if value, ok := record[key].(string); ok {
			return value
		}
	}
	return ""
}

func nestedRecords(record map[string]any) []map[string]any {
	var result []map[string]any
	for _, key := range []string{"payload", "event", "notify", "data", "item", "message"} {
		if value, ok := record[key].(map[string]any); ok {
			result = append(result, value)
		}
	}
	return result
}

func hasEvent(record map[string]any, events map[string]struct{}) bool {
	if _, ok := events[eventName(record)]; ok && eventName(record) != "" {
		return true
	}
	for _, nested := range nestedRecords(record) {
		if hasEvent(nested, events) {
			return true
		}
	}
	return false
}

func textValue(value any) *string {
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(text)
	return &trimmed
}

func notifyText(record map[string]any) *string {
	for _, key := range []string{"last-assistant-message", "lastAssistantMessage", "last_assistant_message"} {
		if text := textValue(record[key]); text != nil {
			return text
		}
	}
	for _, nested := range nestedRecords(record) {
		if text := notifyText(nested); text != nil {
			return text
		}
	}
	return nil
}

func contentText(value any) *string {
	switch item := value.(type) {
	case string:
		return textValue(item)
	case []any:
		var parts []string
		for _, part := range item {
			if text := contentText(part); text != nil {
				parts = append(parts, *text)
			}
		}
		if len(parts) == 0 {
			return nil
		}
		text := strings.Join(parts, "\n")
		return &text
	case map[string]any:
		for _, key := range []string{"text", "output_text", "output-text", "content"} {
			if text := contentText(item[key]); text != nil {
				return text
			}
		}
	}
	return nil
}

func assistantText(record map[string]any) *string {
	message, _ := record["message"].(map[string]any)
	item, _ := record["item"].(map[string]any)
	payload, _ := record["payload"].(map[string]any)
	role := record["role"]
	itemType := ""
	if value, ok := item["type"].(string); ok {
		itemType = value
	} else if value, ok := record["item_type"].(string); ok {
		itemType = value
	}
	if role == "assistant" || message["role"] == "assistant" || payload["role"] == "assistant" {
		value := record["content"]
		if value == nil {
			value = message["content"]
		}
		if value == nil {
			value = payload["content"]
		}
		if value == nil {
			value = record["text"]
		}
		return contentText(value)
	}
	switch itemType {
	case "agent_message", "assistant_message", "output_text", "message":
		value := item["content"]
		if value == nil {
			value = item["text"]
		}
		if value == nil {
			value = record["content"]
		}
		if value == nil {
			value = record["text"]
		}
		return contentText(value)
	}
	for _, nested := range nestedRecords(record) {
		if text := assistantText(nested); text != nil {
			return text
		}
	}
	return nil
}

func readTextFile(path *string) *string {
	if path == nil || *path == "" {
		return nil
	}
	data, err := os.ReadFile(*path)
	if err != nil {
		return nil
	}
	return textValue(string(data))
}

func transcriptResult(path *string) *string {
	raw := readTextFile(path)
	if raw == nil {
		return nil
	}
	var last *string
	for _, line := range strings.Split(*raw, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		var value any
		if json.Unmarshal([]byte(line), &value) != nil {
			continue
		}
		values, ok := value.([]any)
		if !ok {
			values = []any{value}
		}
		for _, item := range values {
			record, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if text := notifyText(record); text != nil {
				last = text
			}
			if text := assistantText(record); text != nil {
				last = text
			}
		}
	}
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
		if text := notifyText(records[index]); text != nil {
			return text
		}
	}
	lastMessage := input.LastMessagePath
	if lastMessage == nil {
		lastMessage = input.OutputLastMessagePath
	}
	if text := readTextFile(lastMessage); text != nil {
		return text
	}
	for index := len(records) - 1; index >= 0; index-- {
		if text := assistantText(records[index]); text != nil {
			return text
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

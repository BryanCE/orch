// Package shared extracts assistant text from transcript values.
package shared

import (
	"encoding/json"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
)

// ContentText flattens a transcript content value to text: a string, a list of contents, or an object that holds its text under a known key.
func ContentText(content json.RawMessage) *string {
	switch orchjson.Kind(content) {
	case '"':
		var text string
		if json.Unmarshal(content, &text) != nil || js.Trim(text) == "" {
			return nil
		}
		text = js.Trim(text)
		return &text
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(content, &items) != nil {
			return nil
		}
		parts := make([]string, 0, len(items))
		for _, item := range items {
			if text := ContentText(item); text != nil {
				parts = append(parts, *text)
			}
		}
		if len(parts) == 0 {
			return nil
		}
		text := strings.Join(parts, "\n")
		return &text
	case '{':
		var fields map[string]json.RawMessage
		if json.Unmarshal(content, &fields) != nil {
			return nil
		}
		for _, key := range []string{"text", "output_text", "output-text", "content"} {
			if text := ContentText(fields[key]); text != nil {
				return text
			}
		}
	}
	return nil
}

// transcriptRecord is the part of a transcript line that carries assistant text; each field holds its JSON as written.
type transcriptRecord struct {
	Role    json.RawMessage `json:"role"`
	Type    json.RawMessage `json:"type"`
	Content json.RawMessage `json:"content"`
	Text    json.RawMessage `json:"text"`
	Message json.RawMessage `json:"message"`
	Data    json.RawMessage `json:"data"`
	Payload json.RawMessage `json:"payload"`
	Item    json.RawMessage `json:"item"`
}

func parseTranscriptRecord(raw json.RawMessage) (transcriptRecord, bool) {
	var record transcriptRecord
	if orchjson.Kind(raw) != '{' || json.Unmarshal(raw, &record) != nil {
		return transcriptRecord{}, false
	}
	return record, true
}

func firstPresent(values ...json.RawMessage) json.RawMessage {
	for _, raw := range values {
		if len(raw) != 0 && string(raw) != "null" {
			return raw
		}
	}
	return nil
}

func isText(raw json.RawMessage, want string) bool {
	var text string
	return json.Unmarshal(raw, &text) == nil && orchjson.Kind(raw) == '"' && text == want
}

// assistantText returns assistant text from a single transcript record.
func assistantText(raw json.RawMessage) *string {
	record, ok := parseTranscriptRecord(raw)
	if !ok {
		return nil
	}
	message, _ := parseTranscriptRecord(record.Message)
	role := firstPresent(record.Role, message.Role)
	if isText(role, "assistant") || isText(record.Type, "assistant") || isText(record.Type, "assistant_message") {
		return ContentText(firstPresent(record.Content, message.Content, record.Text, message.Text))
	}
	for _, nested := range []json.RawMessage{record.Data, record.Payload, record.Item} {
		if text := assistantText(nested); text != nil {
			return text
		}
	}
	return nil
}

// VisitJsonlLines visits each line of a JSONL transcript that is valid JSON.
func VisitJsonlLines(raw string, visit func(line []byte)) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if js.Trim(line) != "" && json.Valid([]byte(line)) {
			visit([]byte(line))
		}
	}
}

// LastAssistantFromJsonl returns the last assistant text in a JSONL transcript.
func LastAssistantFromJsonl(raw *string) *string {
	if raw == nil || js.Trim(*raw) == "" {
		return nil
	}
	var last *string
	VisitJsonlLines(*raw, func(line []byte) {
		records := []json.RawMessage{line}
		if orchjson.Kind(line) == '[' {
			if err := json.Unmarshal(line, &records); err != nil {
				records = []json.RawMessage{line}
			}
		}
		for _, record := range records {
			if text := assistantText(record); text != nil {
				last = text
			}
		}
	})
	return last
}

// TrailingQuestion returns the last line when it ends with a question mark.
func TrailingQuestion(text string) *string {
	trimmed := js.Trim(text)
	lines := strings.Split(trimmed, "\n")
	last := js.Trim(lines[len(lines)-1])
	last = strings.TrimRight(last, "*_`\"')]")
	if strings.HasSuffix(last, "?") {
		return &last
	}
	return nil
}

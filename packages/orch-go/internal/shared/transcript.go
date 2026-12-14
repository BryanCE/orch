// Package shared extracts assistant text from transcript values.
package shared

import (
	"encoding/json"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// ContentText flattens a transcript content value to text.
func ContentText(value any) *string {
	switch x := value.(type) {
	case string:
		text := js.Trim(x)
		if text == "" {
			return nil
		}
		return &text
	case []any:
		parts := make([]string, 0, len(x))
		for _, item := range x {
			if text := ContentText(item); text != nil {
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
			if text := ContentText(x[key]); text != nil {
				return text
			}
		}
	}
	return nil
}

func assistantText(record map[string]any) *string {
	var message map[string]any
	if candidate, ok := record["message"].(map[string]any); ok {
		message = candidate
	}
	role := record["role"]
	if role == nil && message != nil {
		role = message["role"]
	}
	if role == "assistant" || record["type"] == "assistant" || record["type"] == "assistant_message" {
		content := record["content"]
		if content == nil && message != nil {
			content = message["content"]
		}
		if content == nil {
			content = record["text"]
		}
		if content == nil && message != nil {
			content = message["text"]
		}
		return ContentText(content)
	}
	for _, key := range []string{"data", "payload", "item"} {
		if nested, ok := record[key].(map[string]any); ok {
			if text := assistantText(nested); text != nil {
				return text
			}
		}
	}
	return nil
}

// AssistantText returns assistant text from a single transcript record.
func AssistantText(record map[string]any) *string { return assistantText(record) }

// VisitJsonlValues visits each valid JSON value in a JSONL transcript.
func VisitJsonlValues(raw string, visit func(any)) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if js.Trim(line) == "" {
			continue
		}
		var parsed any
		if json.Unmarshal([]byte(line), &parsed) == nil {
			visit(parsed)
		}
	}
}

// LastAssistantFromJsonl returns the last assistant text in a JSONL transcript.
func LastAssistantFromJsonl(raw *string) *string {
	if raw == nil || js.Trim(*raw) == "" {
		return nil
	}
	var last *string
	VisitJsonlValues(*raw, func(parsed any) {
		records, ok := parsed.([]any)
		if !ok {
			records = []any{parsed}
		}
		for _, item := range records {
			if record, ok := item.(map[string]any); ok {
				if text := assistantText(record); text != nil {
					last = text
				}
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

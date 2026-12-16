// Package shared extracts assistant text from transcript values.
package shared

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// ContentText flattens a transcript content value to text: a string, a list of contents, or an object that holds its text under a known key.
func ContentText(content json.RawMessage) orchd.Optional[string] {
	switch orchjson.Kind(content) {
	case '"':
		var text string
		if json.Unmarshal(content, &text) != nil {
			return orchd.Optional[string]{}
		}
		return orchd.NonEmpty(js.Trim(text))
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(content, &items) != nil {
			return orchd.Optional[string]{}
		}
		parts := make([]string, 0, len(items))
		for _, item := range items {
			if text := ContentText(item); text.Set {
				parts = append(parts, text.Value)
			}
		}
		return orchd.Maybe(strings.Join(parts, "\n"), len(parts) > 0)
	case '{':
		var fields map[string]json.RawMessage
		if json.Unmarshal(content, &fields) != nil {
			return orchd.Optional[string]{}
		}
		for _, key := range []string{"text", "output_text", "output-text", "content"} {
			if text := ContentText(fields[key]); text.Set {
				return text
			}
		}
	}
	return orchd.Optional[string]{}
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
func assistantText(raw json.RawMessage) orchd.Optional[string] {
	record, ok := parseTranscriptRecord(raw)
	if !ok {
		return orchd.Optional[string]{}
	}
	message, _ := parseTranscriptRecord(record.Message)
	role := firstPresent(record.Role, message.Role)
	if isText(role, "assistant") || isText(record.Type, "assistant") || isText(record.Type, "assistant_message") {
		return ContentText(firstPresent(record.Content, message.Content, record.Text, message.Text))
	}
	for _, nested := range []json.RawMessage{record.Data, record.Payload, record.Item} {
		if text := assistantText(nested); text.Set {
			return text
		}
	}
	return orchd.Optional[string]{}
}

// FileText is the content of the file at path, absent when there is no path or the file cannot be read.
func FileText(path orchd.Optional[string]) orchd.Optional[string] {
	if path.Value == "" {
		return orchd.Optional[string]{}
	}
	data, err := os.ReadFile(path.Value)
	return orchd.Maybe(string(data), err == nil)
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
func LastAssistantFromJsonl(raw orchd.Optional[string]) orchd.Optional[string] {
	if !raw.Set || js.Trim(raw.Value) == "" {
		return orchd.Optional[string]{}
	}
	var last orchd.Optional[string]
	VisitJsonlLines(raw.Value, func(line []byte) {
		records := []json.RawMessage{line}
		if orchjson.Kind(line) == '[' {
			if err := json.Unmarshal(line, &records); err != nil {
				records = []json.RawMessage{line}
			}
		}
		for _, record := range records {
			if text := assistantText(record); text.Set {
				last = text
			}
		}
	})
	return last
}

// TrailingQuestion returns the last line when it ends with a question mark.
func TrailingQuestion(text string) orchd.Optional[string] {
	trimmed := js.Trim(text)
	lines := strings.Split(trimmed, "\n")
	last := js.Trim(lines[len(lines)-1])
	last = strings.TrimRight(last, "*_`\"')]")
	return orchd.Maybe(last, strings.HasSuffix(last, "?"))
}

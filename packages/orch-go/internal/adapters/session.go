// Package adapters includes session parsing for harness adapters.
package adapters

import (
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// sessionData is the parsed state of a harness session file.
type sessionData struct {
	Exists        bool            `json:"exists"`
	Path          string          `json:"path"`
	Model         *string         `json:"model"`
	Provider      *string         `json:"provider"`
	Thinking      *string         `json:"thinking"`
	Task          *string         `json:"task"`
	LastAssistant *string         `json:"lastAssistant"`
	Cost          float64         `json:"cost"`
	Tokens        tokenTotals     `json:"tokens"`
	Turns         int             `json:"turns"`
	Entries       []*schema.Value `json:"entries"`
}

// tokenTotals holds token counts collected from assistant messages.
type tokenTotals struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
}

// IsToolCallContentBlock reports whether a value is a tool-call content block.
func IsToolCallContentBlock(block *schema.Value) bool {
	return block != nil && block.Kind == schema.Object && block.Text("type") == "toolCall"
}

// BlockText joins text blocks, or returns string content unchanged.
func BlockText(content *schema.Value) string {
	if content == nil {
		return ""
	}
	if content.Kind == schema.String {
		return content.Str
	}
	if content.Kind != schema.Array {
		return ""
	}
	var values []string
	for _, item := range content.Items {
		if item.Kind != schema.Object || item.Text("type") != "text" {
			continue
		}
		values = append(values, item.Text("text"))
	}
	return strings.Join(values, "\n")
}

// ParseSession parses a harness session file, returning an empty session when its path is absent or unreadable.
func ParseSession(sessionPath *string) sessionData {
	path := ""
	if sessionPath != nil {
		path = *sessionPath
	}
	empty := sessionData{Path: path, Tokens: tokenTotals{}, Entries: []*schema.Value{}}
	if sessionPath == nil || path == "" {
		return empty
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return empty
	}
	data := empty
	data.Exists = true
	state := struct{ lastModelChange, lastThinkChange, lastAsstModel, lastAsstProvider *string }{}
	for _, line := range strings.Split(string(raw), "\n") {
		if js.Trim(line) == "" {
			continue
		}
		entry, err := schema.Decode([]byte(line))
		if err != nil || entry.Kind != schema.Object || !validEntry(entry) {
			continue
		}
		data.Entries = append(data.Entries, entry)
		switch entry.Text("type") {
		case "model_change":
			state.lastModelChange = nonempty(entry.Get("modelId"))
			if v := nonempty(entry.Get("provider")); v != nil {
				state.lastAsstProvider = v
			}
		case "thinking_level_change":
			state.lastThinkChange = nonempty(entry.Get("thinkingLevel"))
		case "message":
			message := entry.Get("message")
			if message == nil || message.Kind != schema.Object {
				continue
			}
			role := message.Text("role")
			if role == "user" {
				text := BlockText(message.Get("content"))
				if js.Trim(text) != "" {
					data.Task = &text
				}
			}
			if role == "assistant" {
				data.Turns++
				if v := nonempty(message.Get("model")); v != nil {
					state.lastAsstModel = v
				}
				if v := nonempty(message.Get("provider")); v != nil {
					state.lastAsstProvider = v
				}
				text := BlockText(message.Get("content"))
				if js.Trim(text) != "" {
					data.LastAssistant = &text
				}
				addUsage(&data, message.Get("usage"))
			}
		}
	}
	data.Model = first(state.lastModelChange, state.lastAsstModel)
	data.Provider = state.lastAsstProvider
	data.Thinking = state.lastThinkChange
	return data
}

func first(a, b *string) *string {
	if a != nil {
		return a
	}
	return b
}

// nonempty is the string a value holds, or nil when the value is absent, not a string, or empty.
func nonempty(v *schema.Value) *string {
	if v == nil || v.Kind != schema.String || v.Str == "" {
		return nil
	}
	s := v.Str
	return &s
}

// isKind reports whether a value is present and of the given JSON type.
func isKind(v *schema.Value, kind schema.Kind) bool { return v != nil && v.Kind == kind }

func validEntry(entry *schema.Value) bool {
	if !isKind(entry.Get("type"), schema.String) {
		return false
	}
	for _, key := range []string{"timestamp", "modelId", "provider", "thinkingLevel"} {
		if v := entry.Get(key); v != nil && v.Kind != schema.String {
			return false
		}
	}
	if m := entry.Get("message"); m != nil {
		if m.Kind != schema.Object {
			return false
		}
		if !isKind(m.Get("role"), schema.String) {
			return false
		}
		for _, key := range []string{"model", "provider", "toolName"} {
			if v := m.Get(key); v != nil && v.Kind != schema.String {
				return false
			}
		}
		if v := m.Get("isError"); v != nil && v.Kind != schema.Bool {
			return false
		}
		if v := m.Get("content"); v != nil && v.Kind != schema.String {
			if v.Kind != schema.Array {
				return false
			}
			for _, b := range v.Items {
				if !validBlock(b) {
					return false
				}
			}
		}
		if v := m.Get("usage"); v != nil && !validUsage(v) {
			return false
		}
	}
	return true
}
func validBlock(b *schema.Value) bool {
	if b == nil || b.Kind != schema.Object {
		return false
	}
	kind := b.Get("type")
	if !isKind(kind, schema.String) {
		return false
	}
	if kind.Str == "text" {
		v := b.Get("text")
		return v == nil || v.Kind == schema.String
	}
	if kind.Str == "toolCall" {
		if v := b.Get("name"); v != nil && v.Kind != schema.String {
			return false
		}
		if v := b.Get("arguments"); v != nil && v.Kind != schema.Object {
			return false
		}
	}
	return true
}
func validUsage(v *schema.Value) bool {
	if v == nil || v.Kind != schema.Object {
		return false
	}
	for _, k := range []string{"input", "output", "cacheRead", "cacheWrite"} {
		if n := v.Get(k); n != nil && n.Kind != schema.Number {
			return false
		}
	}
	if n := v.Get("cost"); n != nil && n.Kind != schema.Number {
		if n.Kind != schema.Object {
			return false
		}
		if total := n.Get("total"); total != nil && total.Kind != schema.Number {
			return false
		}
	}
	return true
}
func addUsage(data *sessionData, raw *schema.Value) {
	if raw == nil || raw.Kind != schema.Object {
		return
	}
	for key, target := range map[string]*float64{"input": &data.Tokens.Input, "output": &data.Tokens.Output, "cacheRead": &data.Tokens.CacheRead, "cacheWrite": &data.Tokens.CacheWrite} {
		if n := raw.Get(key); n != nil && n.Kind == schema.Number {
			*target += n.Num
		}
	}
	cost := raw.Get("cost")
	if cost == nil {
		return
	}
	switch cost.Kind {
	case schema.Number:
		data.Cost += cost.Num
	case schema.Object:
		if total := cost.Get("total"); total != nil && total.Kind == schema.Number {
			data.Cost += total.Num
		}
	case schema.Null, schema.Bool, schema.String, schema.Array:
	}
}

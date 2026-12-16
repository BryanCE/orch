// Package adapters includes session parsing for harness adapters.
package adapters

import (
	"os"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// sessionData is the parsed state of a harness session file.
type sessionData struct {
	Exists        bool                   `json:"exists"`
	Path          string                 `json:"path"`
	Model         orchd.Optional[string] `json:"model"`
	Provider      orchd.Optional[string] `json:"provider"`
	Thinking      orchd.Optional[string] `json:"thinking"`
	Task          orchd.Optional[string] `json:"task"`
	LastAssistant orchd.Optional[string] `json:"lastAssistant"`
	Cost          float64                `json:"cost"`
	Tokens        orchd.ReportedTokens   `json:"tokens"`
	Turns         int                    `json:"turns"`
	Entries       []*schema.Value        `json:"entries"`
}

// isToolCallContentBlock reports whether a value is a tool-call content block.
func isToolCallContentBlock(block *schema.Value) bool {
	return block != nil && block.Kind == schema.Object && block.Text("type") == "toolCall"
}

// blockText joins text blocks, or returns string content unchanged.
func blockText(content *schema.Value) string {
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

// parseSession parses a harness session file, returning an empty session when its path is absent or unreadable.
func parseSession(sessionPath orchd.Optional[string]) sessionData {
	path := sessionPath.Value
	empty := sessionData{Path: path, Tokens: orchd.ReportedTokens{}, Entries: []*schema.Value{}}
	if path == "" {
		return empty
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return empty
	}
	scan := sessionScan{data: empty}
	scan.data.Exists = true
	for _, line := range strings.Split(string(raw), "\n") {
		if js.Trim(line) == "" {
			continue
		}
		entry, err := schema.Decode([]byte(line))
		if err != nil || entry.Kind != schema.Object || !validEntry(entry) {
			continue
		}
		scan.data.Entries = append(scan.data.Entries, entry)
		scan.fold(entry)
	}
	data := scan.data
	data.Model = scan.lastModelChange
	if !data.Model.Set {
		data.Model = scan.lastAsstModel
	}
	data.Provider = scan.lastAsstProvider
	data.Thinking = scan.lastThinkChange
	return data
}

// sessionScan is a session read so far: what it found, and the last model, thinking level and
// provider the entries named.
type sessionScan struct {
	data                                                              sessionData
	lastModelChange, lastThinkChange, lastAsstModel, lastAsstProvider orchd.Optional[string]
}

// fold takes one valid entry into the scan.
func (scan *sessionScan) fold(entry *schema.Value) {
	switch entry.Text("type") {
	case "model_change":
		scan.lastModelChange = nonempty(entry.Get("modelId"))
		if v := nonempty(entry.Get("provider")); v.Set {
			scan.lastAsstProvider = v
		}
	case "thinking_level_change":
		scan.lastThinkChange = nonempty(entry.Get("thinkingLevel"))
	case "message":
		if message := entry.Get("message"); message != nil && message.Kind == schema.Object {
			scan.foldMessage(message)
		}
	}
}

// foldMessage takes one message into the scan: a user's text is the task, and an assistant's turn
// counts, names its model and provider, and adds its text and usage.
func (scan *sessionScan) foldMessage(message *schema.Value) {
	switch message.Text("role") {
	case "user":
		if text := blockText(message.Get("content")); js.Trim(text) != "" {
			scan.data.Task = orchd.Some(text)
		}
	case "assistant":
		scan.data.Turns++
		if v := nonempty(message.Get("model")); v.Set {
			scan.lastAsstModel = v
		}
		if v := nonempty(message.Get("provider")); v.Set {
			scan.lastAsstProvider = v
		}
		if text := blockText(message.Get("content")); js.Trim(text) != "" {
			scan.data.LastAssistant = orchd.Some(text)
		}
		addUsage(&scan.data, message.Get("usage"))
	}
}

// nonempty is the string a value holds, absent when the value is absent, not a string, or empty.
func nonempty(v *schema.Value) orchd.Optional[string] {
	if v == nil || v.Kind != schema.String {
		return orchd.Optional[string]{}
	}
	return orchd.NonEmpty(v.Str)
}

// isKind reports whether a value is present and of the given JSON type.
func isKind(v *schema.Value, kind schema.Kind) bool { return v != nil && v.Kind == kind }

func validEntry(entry *schema.Value) bool {
	if !isKind(entry.Get("type"), schema.String) || !optionalKinds(entry, schema.String, "timestamp", "modelId", "provider", "thinkingLevel") {
		return false
	}
	m := entry.Get("message")
	return m == nil || validMessage(m)
}

// optionalKinds reports whether each key of value is absent or holds the kind.
func optionalKinds(value *schema.Value, kind schema.Kind, keys ...string) bool {
	for _, key := range keys {
		if v := value.Get(key); v != nil && v.Kind != kind {
			return false
		}
	}
	return true
}

// validMessage reports whether an entry's message has the shape a session message has.
func validMessage(m *schema.Value) bool {
	if m.Kind != schema.Object || !isKind(m.Get("role"), schema.String) {
		return false
	}
	if !optionalKinds(m, schema.String, "model", "provider", "toolName") || !optionalKinds(m, schema.Bool, "isError") {
		return false
	}
	if v := m.Get("content"); v != nil && !validContent(v) {
		return false
	}
	if v := m.Get("usage"); v != nil && !validUsage(v) {
		return false
	}
	return true
}

// validContent reports whether message content is text or a list of valid blocks.
func validContent(v *schema.Value) bool {
	if v.Kind == schema.String {
		return true
	}
	return v.Kind == schema.Array && slices.IndexFunc(v.Items, func(b *schema.Value) bool { return !validBlock(b) }) < 0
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

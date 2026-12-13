package adapters

import (
	"errors"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// ClaudeBin is the executable of Claude Code.
const ClaudeBin = "claude"

const ClaudeCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"
const ClaudeAIMCPEnv = "ENABLE_CLAUDEAI_MCP_SERVERS"

var ClaudeModelsArgv = []string{"-p", "--setting-sources", "", "--no-session-persistence", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose"}
const ClaudeModelsRequest = "{\"type\":\"control_request\",\"request_id\":\"models\",\"request\":{\"subtype\":\"initialize\"}}\n"

// ClaudeModel is one ModelInfo row of the initialize answer.
type ClaudeModel struct {
	Spec     string `json:"spec"`
	Label    string `json:"label,omitempty"`
	Resolved string `json:"resolved,omitempty"`
}

// ClaudeModelRow reads one ModelInfo row of the initialize answer.
func ClaudeModelRow(entry *schema.Value) []ClaudeModel {
	if entry == nil || entry.Kind != schema.Object { return nil }
	value := entry.Get("value")
	if value == nil || value.Kind != schema.String || value.Str == "" { return nil }
	model := ClaudeModel{Spec: value.Str}
	if label := entry.Get("displayName"); label != nil && label.Kind == schema.String && label.Str != "" { model.Label = label.Str }
	if resolved := entry.Get("resolvedModel"); resolved != nil && resolved.Kind == schema.String && resolved.Str != "" && resolved.Str != value.Str { model.Resolved = resolved.Str }
	return []ClaudeModel{model}
}

// ParseClaudeModelsOutput reads the models in the initialize control response.
func ParseClaudeModelsOutput(stdout string) []ClaudeModel {
	for _, line := range strings.Split(strings.ReplaceAll(stdout, "\r\n", "\n"), "\n") {
		if !strings.Contains(line, "control_response") { continue }
		message, err := schema.Decode([]byte(line))
		if err != nil { continue }
		response := message.Get("response")
		if response == nil || response.Kind != schema.Object { continue }
		body := response.Get("response")
		if body == nil || body.Kind != schema.Object { continue }
		models := body.Get("models")
		if models == nil || models.Kind != schema.Array { continue }
		out := make([]ClaudeModel, 0)
		for _, entry := range models.Items { out = append(out, ClaudeModelRow(entry)...)}
		return out
	}
	return []ClaudeModel{}
}

// ReadTextFile reads a text file, returning nil when it is absent or unreadable.
func ReadTextFile(file *string) *string {
	if file == nil || *file == "" { return nil }
	data, err := os.ReadFile(*file)
	if err != nil { return nil }
	text := string(data)
	return &text
}

type workerSettingsRead struct { Kind string; Reason string; Value *schema.Value }

func readWorkerSettings(path string) workerSettingsRead {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) { return workerSettingsRead{Kind:"absent"} }
		return workerSettingsRead{Kind:"unreadable", Reason:"cannot read " + path + ": " + err.Error()}
	}
	value, err := schema.Decode(data)
	if err != nil || value.Kind != schema.Object { return workerSettingsRead{Kind:"malformed", Reason:"malformed " + path} }
	return workerSettingsRead{Kind:"ok", Value:value}
}

func installSettingsOrEmpty(path string) (*schema.Value, error) {
	read := readWorkerSettings(path)
	switch read.Kind {
	case "ok": return read.Value, nil
	case "absent": return &schema.Value{Kind:schema.Object, Fields:map[string]*schema.Value{}, Keys:[]string{}}, nil
	default: return nil, errors.New(read.Reason)
	}
}

func installSettingsForLaunch(path string) (*schema.Value, error) {
	read := readWorkerSettings(path)
	if read.Kind == "absent" { return nil, errors.New("no " + path + "; run orch setup") }
	if read.Kind != "ok" { return nil, errors.New(read.Reason + "; fix the JSON by hand, then run orch setup") }
	return read.Value, nil
}

func hooksSettingsForLaunch(path string) (*schema.Value, error) {
	value, err := installSettingsForLaunch(path)
	if err != nil { return nil, err }
	hooks := value.Get("hooks")
	if hooks == nil || hooks.Kind != schema.Object { return nil, errors.New(path + " lacks orch's hooks; run orch setup") }
	for _, event := range ClaudeHookEvents { if hooks.Get(event) == nil { return nil, errors.New(path + " lacks orch's hooks; run orch setup") } }
	return value, nil
}

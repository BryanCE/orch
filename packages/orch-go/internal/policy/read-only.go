package policy

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ReadOnlyEnv is the env var orchd sets on a read-only agent.
const ReadOnlyEnvName = orchd.EnvReadOnly

// OutDirEnv is the env var orchd sets on a read-only agent that has an output directory.
const OutDirEnv = orchd.EnvOutDir

// ReadOnly is what a read-only agent is held to.
type ReadOnly = types.ReadOnly

// ReadOnlyGate is what one read-only process runs behind.
type ReadOnlyGateData struct {
	Out   orchd.Optional[string] `json:"out"`
	Cwd   string                 `json:"cwd"`
	Tools types.ToolVocabulary   `json:"tools"`
}

// ReadOnlyEnvVars returns the env that tells an agent's process it is read-only, and where it may write.
func ReadOnlyEnv(readOnly ReadOnly) map[string]string {
	result := map[string]string{ReadOnlyEnvName: "1"}
	if readOnly.Out != nil {
		result[OutDirEnv] = *readOnly.Out
	}
	return result
}

// ReadOnlyGateFor returns the gate a process launched read-only runs behind, or nil when its launch was not read-only.
func ReadOnlyGate(env map[string]string, cwd string, tools types.ToolVocabulary) *ReadOnlyGateData {
	flag, exists := env[ReadOnlyEnvName]
	if !exists || flag == "" {
		return nil
	}
	var out orchd.Optional[string]
	if value := env[OutDirEnv]; value != "" {
		absolute, err := filepath.Abs(value)
		if err == nil {
			out = orchd.Some(absolute)
		}
	}
	absoluteCwd, err := filepath.Abs(cwd)
	if err != nil {
		absoluteCwd = filepath.Clean(cwd)
	}
	return &ReadOnlyGateData{Out: out, Cwd: absoluteCwd, Tools: tools}
}

// ReadOnlyTools returns the tools a read-only agent launches with, in its harness's names.
func ReadOnlyTools(vocabulary types.ToolVocabulary, readOnly ReadOnly) []string {
	tools := append([]string{}, vocabulary.Reads...)
	if readOnly.Out != nil {
		tools = append(tools, vocabulary.Writes...)
	}
	return tools
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func writeTarget(tools types.ToolVocabulary, input json.RawMessage) *string {
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) != nil {
		return nil
	}
	var target string
	if json.Unmarshal(fields[tools.PathField], &target) != nil {
		return nil
	}
	return &target
}

func inside(directory, target string) bool {
	relative, err := filepath.Rel(directory, target)
	if err != nil {
		return false
	}
	return relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

// ReadOnlyRefusal returns what the model is told when a tool call is refused, or nil when the call may run.
func ReadOnlyRefusal(gate ReadOnlyGateData, toolName string, input json.RawMessage) *string {
	if contains(gate.Tools.Reads, toolName) {
		return nil
	}
	if !gate.Out.Set {
		message := "orch refused this tool: this agent is read-only."
		return &message
	}
	var target *string
	if contains(gate.Tools.Writes, toolName) {
		target = writeTarget(gate.Tools, input)
	}
	if target == nil {
		message := "orch refused this tool: this agent is read-only, and writes only inside " + gate.Out.Value + "."
		return &message
	}
	// path.resolve: an absolute target stands on its own, a relative one is under the cwd.
	file := filepath.Clean(*target)
	if !filepath.IsAbs(file) {
		file = filepath.Join(gate.Cwd, *target)
	}
	if inside(gate.Out.Value, file) {
		return nil
	}
	message := "orch refused this write: " + file + " is outside " + gate.Out.Value + ", the only directory this agent may write in."
	return &message
}

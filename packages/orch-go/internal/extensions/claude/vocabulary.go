// Package claude contains Claude-specific vocabulary and session metadata.
package claude

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// ToolClass is a group of Claude's built-in tools.
type ToolClass int

const (
	ReadTools ToolClass = iota
	WriteTools
	ShellTools
)

// Names are the tools of the class, in Claude's names.
func (c ToolClass) Names() []string {
	var names []string
	switch c {
	case ReadTools:
		names = []string{"Read", "Grep", "Glob"}
	case WriteTools:
		names = []string{"Edit", "Write"}
	case ShellTools:
		names = []string{"Bash", "PowerShell"}
	}
	return names
}

// PathField is the field of a tool's input that names the file the tool touches.
const PathField = "file_path"

// EffortOf is Claude's effort setting for a thinking level.
func EffortOf(level types.ThinkingLevel) string {
	var effort string
	switch level {
	case types.ThinkingLevelOff, types.ThinkingLevelMinimal, types.ThinkingLevelLow:
		effort = "low"
	case types.ThinkingLevelMedium:
		effort = "medium"
	case types.ThinkingLevelHigh:
		effort = "high"
	case types.ThinkingLevelXhigh:
		effort = "xhigh"
	case types.ThinkingLevelMax:
		effort = "max"
	}
	return effort
}

// classicEventPrefix is the namespace Claude gives classic hook events.
const classicEventPrefix = "classic."

// isEnvelopeField reports whether word is a hook payload field shared by every event.
func isEnvelopeField(word string) bool {
	switch word {
	case "cwd", "hook_event_name", "permission_mode", "prompt_id", "scratchpad_dir", "session_id", "tool_use_id", "transcript_path":
		return true
	}
	return false
}

// ClaudeModSupported is the supported Claude Code version range for the mod.
const ClaudeModSupported = ">=2.1.339"

// ClaudeHooksSupported is the supported Claude Code version range for the hook shim.
const ClaudeHooksSupported = ">=2.1.145"

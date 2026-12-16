// Package claude contains Claude-specific vocabulary and session metadata.
package claude

import (
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// toolClass is a group of Claude's built-in tools.
type toolClass int

const (
	ToolClassRead toolClass = iota
	ToolClassWrite
	ToolClassShell
)

// Names are the tools of the class, in Claude's names. This is the one place the tool names are spelled.
func (c toolClass) Names() []string {
	var names []string
	switch c {
	case ToolClassRead:
		names = []string{"Read", "Grep", "Glob"}
	case ToolClassWrite:
		names = []string{"Edit", "Write"}
	case ToolClassShell:
		names = []string{"Bash", "PowerShell"}
	}
	return names
}

// isShellTool reports whether name is one of Claude's shell tools.
func isShellTool(name string) bool {
	return slices.Contains(ToolClassShell.Names(), name)
}

// isWriteTool reports whether name is one of Claude's tools that write.
func isWriteTool(name string) bool {
	return slices.Contains(ToolClassWrite.Names(), name)
}

// PathField is the field of a tool's input that names the file the tool touches.
const PathField = "file_path"

// EffortOf is Claude's effort word for a thinking level. It returns false for a level Claude has no word for.
func EffortOf(level types.ThinkingLevel) (string, bool) {
	switch level {
	case types.ThinkingLevelOff, types.ThinkingLevelMinimal, types.ThinkingLevelLow:
		return "low", true
	case types.ThinkingLevelMedium:
		return "medium", true
	case types.ThinkingLevelHigh:
		return "high", true
	case types.ThinkingLevelXhigh:
		return "xhigh", true
	case types.ThinkingLevelMax:
		return "max", true
	}
	return "", false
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

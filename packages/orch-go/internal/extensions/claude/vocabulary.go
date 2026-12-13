// Package claude contains Claude-specific vocabulary and session metadata.
package claude

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// ClaudeEffortLevels maps each thinking level to Claude's effort setting.
var ClaudeEffortLevels = map[types.ThinkingLevel]string{
	types.ThinkingLevelOff: "low", types.ThinkingLevelMinimal: "low", types.ThinkingLevelLow: "low",
	types.ThinkingLevelMedium: "medium", types.ThinkingLevelHigh: "high", types.ThinkingLevelXhigh: "xhigh", types.ThinkingLevelMax: "max",
}

// ClaudeTools are Claude's built-in tools.
var ClaudeTools = types.ToolVocabulary{Reads: []string{"Read", "Grep", "Glob"}, Writes: []string{"Edit", "Write"}, PathField: "file_path", Shells: []string{"Bash", "PowerShell"}}

// ReportedEvents are the session events Claude reports to orchd.
var ReportedEvents = []string{
	"agent.spawn", "classic.Notification", "classic.PermissionRequest", "classic.PostToolUse", "classic.PreCompact", "classic.Stop", "classic.StopFailure", "classic.SubagentStop",
	"command.run", "mcp.call", "prompt.submit", "session.compact", "session.end", "session.start", "skill.prompt", "tool.call", "turn.abort", "turn.complete", "turn.start",
}

// ClassicEventPrefix is the namespace Claude gives classic hook events.
const ClassicEventPrefix = "classic."

// EventEnvelopeFields are hook payload fields shared by every event.
var EventEnvelopeFields = []string{"cwd", "hook_event_name", "permission_mode", "prompt_id", "scratchpad_dir", "session_id", "tool_use_id", "transcript_path"}

// ClaudeModSupported is the supported Claude Code version range for the mod.
const ClaudeModSupported = ">=2.1.339"

// ClaudeHooksSupported is the supported Claude Code version range for the hook shim.
const ClaudeHooksSupported = ">=2.1.145"

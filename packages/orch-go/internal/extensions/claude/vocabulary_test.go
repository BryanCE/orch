package claude

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestVocabularyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/claude/vocabulary.ts") {
		switch recorded.Fn {
		case "CLAUDE_EFFORT_LEVELS":
			efforts := map[types.ThinkingLevel]string{
				types.ThinkingLevelOff: "low", types.ThinkingLevelMinimal: "low", types.ThinkingLevelLow: "low",
				types.ThinkingLevelMedium: "medium", types.ThinkingLevelHigh: "high", types.ThinkingLevelXhigh: "xhigh", types.ThinkingLevelMax: "max",
			}
			parity.Same(t, recorded, efforts)
			for level, effort := range efforts {
				if got := EffortOf(level); got != effort {
					t.Errorf("EffortOf(%v) = %q, want %q", level, got, effort)
				}
			}
		case "CLAUDE_TOOLS":
			parity.Same(t, recorded, types.ToolVocabulary{
				Reads: []string{"Read", "Grep", "Glob"}, Writes: []string{"Edit", "Write"},
				PathField: PathField, Shells: []string{"Bash", "PowerShell"},
			})
		case "REPORTED_EVENTS":
			parity.Same(t, recorded, []string{
				"agent.spawn", "classic.Notification", "classic.PermissionRequest", "classic.PostToolUse", "classic.PreCompact", "classic.Stop", "classic.StopFailure", "classic.SubagentStop",
				"command.run", "mcp.call", "prompt.submit", "session.compact", "session.end", "session.start", "skill.prompt", "tool.call", "turn.abort", "turn.complete", "turn.start",
			})
		case "CLASSIC_EVENT_PREFIX":
			parity.Same(t, recorded, classicEventPrefix)
		case "EVENT_ENVELOPE_FIELDS":
			envelope := []string{"cwd", "hook_event_name", "permission_mode", "prompt_id", "scratchpad_dir", "session_id", "tool_use_id", "transcript_path"}
			parity.Same(t, recorded, envelope)
			for _, field := range envelope {
				if !isEnvelopeField(field) {
					t.Errorf("isEnvelopeField(%q) = false, want true", field)
				}
			}
		case "CLAUDE_MOD_SUPPORTED":
			parity.Same(t, recorded, ClaudeModSupported)
		case "CLAUDE_HOOKS_SUPPORTED":
			parity.Same(t, recorded, ClaudeHooksSupported)
		default:
			t.Fatalf("unknown parity value %q", recorded.Fn)
		}
	}
}

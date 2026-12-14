package claude

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestVocabularyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/claude/vocabulary.ts") {
		switch recorded.Fn {
		case "CLAUDE_EFFORT_LEVELS":
			parity.Same(t, recorded, ClaudeEffortLevels)
		case "CLAUDE_TOOLS":
			parity.Same(t, recorded, ClaudeTools())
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

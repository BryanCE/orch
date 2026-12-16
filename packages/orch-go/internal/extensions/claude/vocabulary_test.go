package claude_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestVocabularyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/claude/vocabulary.ts") {
		switch recorded.Fn {
		case "CLAUDE_EFFORT_LEVELS":
			checkEffortLevels(t, recorded)
		case "CLAUDE_TOOLS":
			checkToolVocabulary(t, recorded)
		case "REPORTED_EVENTS":
			checkReportedEvents(t, recorded)
		case "CLASSIC_EVENT_PREFIX":
			parity.Same(t, recorded, claude.ClassicEventPrefix)
		case "EVENT_ENVELOPE_FIELDS":
			checkEnvelopeFields(t, recorded)
		case "CLAUDE_MOD_SUPPORTED":
			parity.Same(t, recorded, claude.ClaudeModSupported)
		case "CLAUDE_HOOKS_SUPPORTED":
			parity.Same(t, recorded, claude.ClaudeHooksSupported)
		default:
			t.Fatalf("unknown parity value %q", recorded.Fn)
		}
	}
}

func checkEffortLevels(t *testing.T, recorded parity.Call) {
	efforts := map[types.ThinkingLevel]string{
		types.ThinkingLevelOff: "low", types.ThinkingLevelMinimal: "low", types.ThinkingLevelLow: "low",
		types.ThinkingLevelMedium: "medium", types.ThinkingLevelHigh: "high", types.ThinkingLevelXhigh: "xhigh", types.ThinkingLevelMax: "max",
	}
	parity.Same(t, recorded, efforts)
	for level, effort := range efforts {
		if got, ok := claude.EffortOf(level); !ok || got != effort {
			t.Errorf("EffortOf(%v) = %q, %v, want %q", level, got, ok, effort)
		}
	}
	if _, ok := claude.EffortOf("none"); ok {
		t.Error("EffortOf(none) reports a word, want none")
	}
}

func checkToolVocabulary(t *testing.T, recorded parity.Call) {
	parity.Same(t, recorded, types.ToolVocabulary{
		Reads: claude.ToolClassRead.Names(), Writes: claude.ToolClassWrite.Names(),
		PathField: claude.PathField, Shells: claude.ToolClassShell.Names(),
	})
}

func checkReportedEvents(t *testing.T, recorded parity.Call) {
	parity.Same(t, recorded, []string{
		"agent.spawn", "classic.Notification", "classic.PermissionRequest", "classic.PostToolUse", "classic.PreCompact", "classic.Stop", "classic.StopFailure", "classic.SubagentStop",
		"command.run", "mcp.call", "prompt.submit", "session.compact", "session.end", "session.start", "skill.prompt", "tool.call", "turn.abort", "turn.complete", "turn.start",
	})
}

func checkEnvelopeFields(t *testing.T, recorded parity.Call) {
	envelope := []string{"cwd", "hook_event_name", "permission_mode", "prompt_id", "scratchpad_dir", "session_id", "tool_use_id", "transcript_path"}
	parity.Same(t, recorded, envelope)
	for _, field := range envelope {
		if !claude.IsEnvelopeField(field) {
			t.Errorf("isEnvelopeField(%q) = false, want true", field)
		}
	}
}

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
			parity.Same(t, recorded, reportedEvents())
		case "CLASSIC_EVENT_PREFIX":
			parity.Same(t, recorded, classicEventPrefix)
		case "EVENT_ENVELOPE_FIELDS":
			parity.Same(t, recorded, eventEnvelopeFields())
		case "CLAUDE_MOD_SUPPORTED":
			parity.Same(t, recorded, ClaudeModSupported)
		case "CLAUDE_HOOKS_SUPPORTED":
			parity.Same(t, recorded, ClaudeHooksSupported)
		default:
			t.Fatalf("unknown parity value %q", recorded.Fn)
		}
	}
}

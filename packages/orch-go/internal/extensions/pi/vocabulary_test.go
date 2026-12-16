package pi_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestVocabularyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/pi/vocabulary.ts") {
		switch recorded.Fn {
		case "PI_TOOLS":
			parity.Same(t, recorded, types.ToolVocabulary{Reads: []string{"read", "grep", "find", "ls"}, Writes: []string{"edit", "write"}, PathField: "path", Shells: []string{"bash", "powershell"}})
		case "PI_IDENTITY":
			parity.Same(t, recorded, types.HarnessIdentity{AgentID: "pi", SettleEvent: "agent_settled", Tools: types.ToolVocabulary{Reads: []string{"read", "grep", "find", "ls"}, Writes: []string{"edit", "write"}, PathField: "path", Shells: []string{"bash", "powershell"}}})
		default:
			t.Fatalf("unknown parity value %q", recorded.Fn)
		}
	}
}

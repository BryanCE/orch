package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestVocabularyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/vocabulary.ts") {
		switch call.Fn {
		case "term":
			parity.Same(t, call, Term(parity.Arg[string](t, call, 0)))
		case "roleOf":
			parity.Same(t, call, RoleOf(parity.Arg[struct {
				ID          string `json:"id"`
				RootAgentID string `json:"rootAgentId"`
			}](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

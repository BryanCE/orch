package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestVocabularyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/vocabulary.ts") {
		switch call.Fn {
		case "term":
			parity.Same(t, call, policy.Term(parity.Arg[string](t, call, 0)))
		case "roleOf":
			parity.Same(t, call, policy.RoleOf(parity.Arg[struct {
				ID          types.AgentId `json:"id"`
				RootAgentID types.AgentId `json:"rootAgentId"`
			}](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

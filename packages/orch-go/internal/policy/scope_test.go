package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"
)

func TestScopeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/scope.ts") {
		switch call.Fn {
		case "agentInMineScope":
			parity.Same(t, call, policy.AgentInMineScope(parity.Arg[policy.AgentScopeInput](t, call, 0)))
		case "agentInScope":
			parity.Same(t, call, policy.AgentInScope(parity.Arg[policy.AgentScopeInput](t, call, 0)))
		case "resolveCallerScopeOf":
			choice := parity.Arg[policy.CallerScopeChoice](t, call, 0)
			self := parity.Arg[struct {
				ID orchd.Optional[string] `json:"id"`
			}](t, call, 1)
			parity.Same(t, call, policy.ResolveCallerScopeOf(choice, self))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

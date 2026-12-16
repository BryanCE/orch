package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestScopeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/scope.ts") {
		switch call.Fn {
		case "agentInMineScope":
			parity.Same(t, call, AgentInMineScope(parity.Arg[AgentScopeInput](t, call, 0)))
		case "agentInScope":
			parity.Same(t, call, AgentInScope(parity.Arg[AgentScopeInput](t, call, 0)))
		case "resolveCallerScopeOf":
			choice := parity.Arg[CallerScopeChoice](t, call, 0)
			self := parity.Arg[struct {
				ID orchd.Optional[string] `json:"id"`
			}](t, call, 1)
			parity.Same(t, call, ResolveCallerScopeOf(choice, self))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

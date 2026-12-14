package spawn

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPlanDirectParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/plan.ts")
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "localAgentPlan":
				name := parity.Arg[string](t, call, 0)
				form := parity.Arg[*types.FormId](t, call, 1)
				_, err := LocalAgentPlan(SpawnAgentPlan{Name: name, Form: form})
				parity.SameResult(t, call, nil, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

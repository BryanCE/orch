package spawn_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
				form := parity.Arg[orchd.Optional[types.FormId]](t, call, 1)
				_, err := spawn.LocalAgentPlan(spawn.SpawnAgentPlan{Name: name, Form: form})
				parity.SameError(t, call, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

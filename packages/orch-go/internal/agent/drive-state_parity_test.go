package agent_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestDriveStateParity checks the fleet's drive states over an empty fleet, which reads no store,
// against drive-state.ts.
func TestDriveStateParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent/drive-state.ts") {
		switch call.Fn {
		case "fleetDriveStates":
			facts := agent.FleetLeaseFacts(context.Background(), processplace.NewLiveness(processidentity.OSProbe{}, nil), nil, map[string]orchd.AgentView{}, nil)
			state, err := agent.FleetDriveStates(facts, parity.Arg[orchd.Optional[string]](t, call, 1))(types.AgentId(parity.Arg[string](t, call, 0)))
			parity.SameResult(t, call, state, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

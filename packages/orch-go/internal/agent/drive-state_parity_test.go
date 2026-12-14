package agent

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestDriveStateParity checks the fleet's drive states over an empty fleet, which reads no store,
// against drive-state.ts.
func TestDriveStateParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent/drive-state.ts") {
		switch call.Fn {
		case "fleetDriveStates":
			facts := FleetLeaseFacts(context.Background(), processidentity.OSProbe{}, nil, map[string]orchd.AgentView{}, nil)
			state, err := FleetDriveStates(facts, parity.Arg[*string](t, call, 1))(parity.Arg[string](t, call, 0))
			parity.SameResult(t, call, state, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

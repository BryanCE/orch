package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestFleetHandlersParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/fleet.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "fleetSnapshot":
				params := parity.Arg[wire.FleetParams](t, call, 0)
				got, err := FleetSnapshot(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "capacityOf":
				params := parity.Arg[wire.CapacityParams](t, call, 0)
				got, err := CapacityOf(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "runsOf":
				params := parity.Arg[wire.RunsParams](t, call, 0)
				got, err := RunsOf(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "runOf":
				params := parity.Arg[wire.RunParams](t, call, 0)
				got, err := RunOf(ctx, db, params)
				parity.SameResult(t, call, got, err)
			case "agentStatusOf":
				params := parity.Arg[wire.AgentStatusParams](t, call, 0)
				got, err := AgentStatusOf(ctx, db, params)
				parity.SameResult(t, call, got, err)
			case "processLive":
				params := parity.Arg[wire.ProcessLiveParams](t, call, 0)
				got, err := ProcessLive(ctx, processidentity.OSProbe{}, db, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

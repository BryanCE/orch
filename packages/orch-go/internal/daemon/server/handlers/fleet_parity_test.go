package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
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
				got, err := handlers.FleetSnapshot(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "capacityOf":
				params := parity.Arg[wire.CapacityParams](t, call, 0)
				got, err := handlers.CapacityOf(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "runsOf":
				params := parity.Arg[wire.RunsParams](t, call, 0)
				got, err := handlers.RunsOf(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "runOf":
				params := parity.Arg[wire.RunParams](t, call, 0)
				got, err := handlers.RunOf(ctx, db, params)
				parity.SameResult(t, call, got, err)
			case "agentStatusOf":
				params := parity.Arg[wire.AgentStatusParams](t, call, 0)
				got, err := handlers.AgentStatusOf(ctx, db, params)
				parity.SameResult(t, call, got, err)
			case "processLive":
				params := parity.Arg[wire.ProcessLiveParams](t, call, 0)
				got, err := handlers.ProcessLive(ctx, state.Liveness, db, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

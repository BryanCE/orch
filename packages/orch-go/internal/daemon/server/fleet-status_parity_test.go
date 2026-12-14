package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestBuildFleetStatusParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/fleet-status.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "buildFleetStatus":
				settings, err := server.GlobalSettings(ctx, state)
				if err != nil {
					t.Fatal(err)
				}
				options := parity.Arg[server.FleetStatusOptions](t, call, 1)
				got, err := server.BuildFleetStatus(ctx, state.Directory, db, settings, options)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

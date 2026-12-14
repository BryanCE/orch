package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHeldCapacityParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/capacity.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	cache := server.NewCapacityCache(state.Directory, state.Store.Get(), state.Presence)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "heldCapacity":
				settings, err := server.GlobalSettings(ctx, state)
				if err != nil {
					t.Fatal(err)
				}
				got, err := cache.HeldCapacity(ctx, &settings)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

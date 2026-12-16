package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRestartPipesParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/restart-form.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	agent, err := processplace.PlaceHere(ctx, db, "worker-a")
	if err != nil {
		t.Fatal(err)
	}
	adapter, found := adapters.GetAdapter(types.AdapterId("pi"), state.PackageRoot(), state.Presence)
	if !found {
		t.Fatal("pi adapter is not registered")
	}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "restartPipes":
				got, err := handlers.RestartPipes(ctx, state, agent, *adapter)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

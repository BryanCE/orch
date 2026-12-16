package server_test

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWorkerTextParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/worker-header.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	project, err := state.Services.SettingsFor(orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "workerText":
				agentID := parity.Arg[string](t, call, 0)
				text := parity.Arg[string](t, call, 1)
				worker := parity.Arg[orchd.WorkerRequest](t, call, 2)
				got, err := server.WorkerText(os.Getenv, ctx, state, types.AgentId(agentID), project, text, worker, types.WorkerHeaderContext{}, nil)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

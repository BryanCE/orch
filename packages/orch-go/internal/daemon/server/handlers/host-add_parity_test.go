package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestHostAddParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/host-add.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "scanHost":
				params := parity.Arg[wire.HostScanParams](t, call, 0)
				got, err := handlers.ScanHost(ctx, state, params, run.Exec)
				parity.SameResult(t, call, got, err)
			case "trustHost":
				params := parity.Arg[wire.HostTrustParams](t, call, 0)
				got, err := handlers.TrustHost(ctx, state, params, run.Exec)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

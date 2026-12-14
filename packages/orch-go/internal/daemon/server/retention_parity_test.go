package server_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSweepExpiredRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/retention.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "sweepExpiredRows":
				settings := parity.Arg[types.OrchSettingsRetention](t, call, 0)
				now := parity.Arg[int64](t, call, 1)
				got := server.SweepExpiredRows(ctx, types.OrchDir(dir), state.Store.Get(), state.Presence, state.Backends, server.SweepSettings{Retention: settings}, time.UnixMilli(now), nil)
				t.Logf("Go deleted: %+v", got)
				parity.Same(t, call, got)
			case "selectRuns":
				got, err := state.Store.Get().SelectRuns(ctx, nil, nil)
				parity.SameResult(t, call, got, err)
			case "selectOpenOutboxForTarget":
				target := parity.Arg[string](t, call, 0)
				got, err := state.Store.Get().SelectOpenOutboxForTarget(ctx, target)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

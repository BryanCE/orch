package council_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestScoreFinishedRunParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/council.ts", dir)
	_, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "scoreFinishedRun":
				run := parity.Arg[orchd.RunRecord](t, call, 0)
				now := parity.Arg[int64](t, call, 1)
				err := council.ScoreFinishedRun(context.Background(), state.Directory, state.Store.Get(), state.Presence, run, time.UnixMilli(now))
				parity.SameResult(t, call, nil, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

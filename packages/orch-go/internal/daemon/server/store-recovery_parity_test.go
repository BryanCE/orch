package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReopenReplacedStoreParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/store-recovery.ts", dir)
	ctx := context.Background()
	handle, err := store.OpenHandle(ctx, dir, time.Second, testprobe.Process{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "reopenReplacedStore":
				orchDir := parity.Arg[types.OrchDir](t, call, 0)
				parity.SameResult(t, call, nil, ReopenReplacedStore(ctx, handle, orchDir, logtest.Discard{}))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

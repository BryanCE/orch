package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOwnershipParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/ownership.ts", dir)
	deps := server.DefaultOwnershipDeps()
	orchDir := types.OrchDir(dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "acquireDaemonLock":
				acquired, err := server.AcquireDaemonLock(orchDir, deps)
				parity.SameResult(t, call, acquired, err)
			case "releaseDaemonLock":
				err := server.ReleaseDaemonLock(orchDir)
				parity.SameResult(t, call, nil, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

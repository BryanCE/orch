package server_test

import (
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOwnershipParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/ownership.ts", dir)
	deps := server.DefaultOwnershipDeps(testprobe.Process{})
	boot, err := server.BootState(os.Args[0], time.Now())
	if err != nil {
		t.Fatal(err)
	}
	orchDir := types.OrchDir(dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "acquireDaemonLock":
				acquired, err := server.AcquireDaemonLock(orchDir, boot, deps)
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

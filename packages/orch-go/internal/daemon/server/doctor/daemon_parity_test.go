package doctor_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDaemonChecksParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/daemon.ts", dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			orchDir := types.OrchDir(parity.Arg[string](t, call, 0))
			switch call.Fn {
			case "checkDaemonPresence":
				got := doctor.CheckDaemonPresence(orchDir, func(int64) bool { return false })
				parity.Same(t, call, got)
			case "checkDaemonLock":
				got := doctor.CheckDaemonLock(orchDir, func(int64) bool { return false })
				parity.Same(t, call, got)
			case "checkDaemonStaleness":
				got, err := doctor.CheckDaemonStaleness(orchDir, func(int64) bool { return false })
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

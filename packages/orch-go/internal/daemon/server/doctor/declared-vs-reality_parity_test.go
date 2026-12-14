package doctor_test

import (
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDeclaredVsRealityNoStoreParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/declared-vs-reality.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkDeclaredVsReality":
				absentStore := types.OrchDir(parity.Arg[string](t, call, 0))
				if absentStore != types.OrchDir(filepath.Join(dir, "absent-store")) {
					t.Fatalf("unexpected no-store directory %q", absentStore)
				}
				got, err := doctor.CheckDeclaredVsReality(ctx, state.Liveness, state.Backends, absentStore, state.Store.Get(), nil)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

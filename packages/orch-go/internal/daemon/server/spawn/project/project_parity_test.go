package project

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestProjectParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/project.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "recordedProject":
				agent := parity.Arg[string](t, call, 0)
				got, err := RecordedProject(ctx, state.Store.Get(), agent)
				parity.SameResult(t, call, got, err)
			case "projectDirectory":
				agent := parity.Arg[*string](t, call, 0)
				fallback := parity.Arg[string](t, call, 1)
				got, err := ProjectDirectory(ctx, state.Store.Get(), agent, fallback)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

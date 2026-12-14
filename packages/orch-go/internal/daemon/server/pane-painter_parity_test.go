package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCreatePanePainterParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/pane-painter.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	paint := server.CreatePanePainter(ctx, state.Backends, types.OrchDir(dir), state.Store.Get(), state.Presence)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "createPanePainter":
				agentID := parity.Arg[string](t, call, 0)
				snapshot := parity.Arg[types.PaneStatusSnapshot](t, call, 1)
				err := paint(agentID, snapshot)
				parity.SameResult(t, call, nil, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

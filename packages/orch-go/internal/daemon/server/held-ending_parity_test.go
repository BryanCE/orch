package server_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEndHeldAgentsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/held-ending.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	state.Held = server.NewPtyHold(nil, pty.HeldScreens, func() types.HeldPtySettings {
		return types.HeldPtySettings{Cols: 80, Rows: 24, ScrollbackLines: 100, Term: "xterm-256color"}
	}, nil, nil, state.Services.Logger)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "endHeldAgents":
				why := parity.Arg[string](t, call, 0)
				err := server.EndHeldAgents(ctx, state, why, func() time.Time { return time.UnixMilli(0) })
				parity.SameError(t, call, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

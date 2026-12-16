package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

// TestGateToolCallParity compares the store-decided unknown-agent ruling with TypeScript.
func TestGateToolCallParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/tool-gate.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "gateToolCall":
				request := parity.Arg[wire.ToolGateParams](t, call, 0)
				ruling, err := server.LockRulingSettings(ctx, state, orchd.Some(request.Key), request.Cwd)
				if err != nil {
					t.Fatal(err)
				}
				got, err := handlers.GateToolCall(ctx, state, ruling, request)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

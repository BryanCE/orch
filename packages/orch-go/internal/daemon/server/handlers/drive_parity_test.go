package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestDriveHandlersParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/drive.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "abortAnywhere":
				params := parity.Arg[wire.AbortParams](t, call, 0)
				got, err := AbortAnywhere(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "closeAnywhere":
				params := parity.Arg[wire.AgentClosedParams](t, call, 0)
				got, err := CloseAnywhere(ctx, state, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

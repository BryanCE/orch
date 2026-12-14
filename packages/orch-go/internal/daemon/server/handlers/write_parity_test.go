package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGovernWriteParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/write.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	state.Services.Logger = cleanTestLogger{}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "governWrite":
				target := parity.Arg[string](t, call, 0)
				params := parity.Arg[orchd.Governance](t, call, 1)
				err := GovernWrite(ctx, state, target, params, types.LogContext{})
				parity.SameResult(t, call, nil, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

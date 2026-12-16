package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGrantSignerParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/grant-signer.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "readSigner":
				got, err := handlers.ReadSigner(ctx, state, types.GrantSettings{})
				parity.SameResult(t, call, got, err)
			case "setSigner":
				params := parity.Arg[wire.GrantSignerSetParams](t, call, 0)
				got, err := handlers.SetSigner(ctx, state, types.GrantSettings{}, params)
				parity.SameResult(t, call, got, err)
			case "testSigner":
				params := parity.Arg[wire.GrantTestParams](t, call, 0)
				got, err := handlers.TestSigner(ctx, state, types.GrantSettings{}, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

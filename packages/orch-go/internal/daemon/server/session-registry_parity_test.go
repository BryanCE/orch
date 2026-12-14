package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestSessionRegistryParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/session-registry.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "registerSession":
				params := parity.Arg[orchd.SessionClaim](t, call, 0)
				daemonToken := parity.Arg[string](t, call, 1)
				got, err := server.RegisterSession(ctx, state, params, daemonToken, nil)
				parity.SameResult(t, call, got, err)
			case "claimIdentity":
				params := parity.Arg[wire.ClaimIdentityParams](t, call, 0)
				daemonToken := parity.Arg[string](t, call, 1)
				got, err := server.ClaimIdentity(ctx, state, params, daemonToken)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

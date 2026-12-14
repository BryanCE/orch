package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

// TestResolveEntityParity compares ResolveTargetEntity and ResolveLifecycleEntity with the TypeScript
// resolve handlers over the store the script seeds. Only the unknown target is recorded, so only its
// refusal is compared here.
func TestResolveEntityParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/resolve.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "resolveTargetEntity":
				params := parity.Arg[wire.ResolveTargetParams](t, call, 0)
				got, err := ResolveTargetEntity(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "resolveLifecycleEntity":
				params := parity.Arg[wire.ResolveLifecycleParams](t, call, 0)
				got, err := ResolveLifecycleEntity(ctx, state, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

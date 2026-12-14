package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPeerParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/peer.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "requirePeer":
				request := parity.Arg[types.RpcRequestContext](t, call, 0)
				got, err := RequirePeer(request)
				parity.SameResult(t, call, got, err)
			case "requireOriginPeer":
				request := parity.Arg[types.RpcRequestContext](t, call, 1)
				key := parity.Arg[string](t, call, 2)
				got, err := RequireOriginPeer(ctx, state.Store.Get(), request, key)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

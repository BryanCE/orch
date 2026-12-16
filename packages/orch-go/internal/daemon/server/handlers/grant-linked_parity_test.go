package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGrantLinkedParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/grant-linked.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "peerGrants":
				got, err := handlers.PeerGrants(ctx, state.Store.Get(), types.RpcRequestContext{})
				parity.SameResult(t, call, got, err)
			case "peerGrant":
				params := parity.Arg[wire.PeerGrantParams](t, call, 0)
				got, err := handlers.PeerGrant(ctx, state.Store.Get(), params, types.RpcRequestContext{}, time.UnixMilli(100))
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

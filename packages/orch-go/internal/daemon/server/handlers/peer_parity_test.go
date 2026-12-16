package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// peerContext is the part of a recorded request context the peer checks read: the linked host that
// sent the request, or none when the request came from this machine. The screens are a live
// connection and cannot be recorded, so the test builds the context from this part alone.
type peerContext struct {
	Peer orchd.Optional[orchd.HostId] `json:"peer"`
}

func (c peerContext) request() types.RpcRequestContext {
	return types.RpcRequestContext{Peer: c.Peer}
}

func TestPeerParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/peer.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "requirePeer":
				request := parity.Arg[peerContext](t, call, 0)
				got, err := handlers.RequirePeer(request.request())
				parity.SameResult(t, call, got, err)
			case "requireOriginPeer":
				request := parity.Arg[peerContext](t, call, 1)
				key := parity.Arg[string](t, call, 2)
				got, err := handlers.RequireOriginPeer(ctx, state.Store.Get(), request.request(), types.AgentId(key))
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

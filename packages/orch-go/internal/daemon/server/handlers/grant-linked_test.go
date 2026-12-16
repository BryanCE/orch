package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPeerGrantsRefusesWithoutAPeer(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	if _, err := handlers.PeerGrants(ctx, state.Store.Get(), types.RpcRequestContext{}); err == nil {
		t.Fatal("a request with no peer was served")
	}
}

func TestPeerGrantRefusesWithoutAPeer(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	decided, err := orchd.NewOriginDecisionDeny(orchd.OriginDecisionDeny{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := handlers.PeerGrant(ctx, state.Store.Get(), wire.PeerGrantParams{Id: "request-1", Decided: decided}, types.RpcRequestContext{}, time.UnixMilli(1)); err == nil {
		t.Fatal("a decision with no peer was recorded")
	}
}

func TestPeerGrantsListsNothingForAPeerWithNoRequests(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	peer := orchd.HostId("peer-a")
	got, err := handlers.PeerGrants(ctx, state.Store.Get(), types.RpcRequestContext{Peer: orchd.Some(peer)})
	if err != nil || len(got.Requests) != 0 {
		t.Fatalf("PeerGrants = %+v, %v", got, err)
	}
}

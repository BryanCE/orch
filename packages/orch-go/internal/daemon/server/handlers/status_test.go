package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWithHostFactsKeepsWhoAskedAndWhoHolds(t *testing.T) {
	asked := "peer-a"
	backend := "tmux"
	row := orchd.StatusRow{Key: "agent-a", AskedBy: orchd.Some(asked), State: "idle", Model: "old"}
	there := orchd.StatusRow{Key: "agent-a", Backend: orchd.Some(backend), State: "working", Model: "new", Alive: true, Cost: 2}
	got := handlers.XWithHostFacts(row, there)
	if got.State != "working" || got.Model != "new" || !got.Alive || got.Cost != 2 || !got.Backend.Set || got.Backend.Value != "tmux" {
		t.Fatalf("withHostFacts = %+v", got)
	}
	if !got.AskedBy.Set || got.AskedBy.Value != "peer-a" || got.Key != "agent-a" {
		t.Fatalf("withHostFacts lost the reference row: %+v", got)
	}
}

func TestPeerStatusRefusesWithoutAPeer(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	if _, err := handlers.PeerStatus(ctx, state, types.RpcRequestContext{}); err == nil {
		t.Fatal("a request with no peer was served")
	}
}

func TestStatusAnywhereEmptyFleet(t *testing.T) {
	ctx, state := hostTestState(t)
	got, err := handlers.StatusAnywhere(ctx, state, wire.StatusParams{})
	if err != nil || len(got.Rows) != 0 {
		t.Fatalf("StatusAnywhere = %+v, %v", got, err)
	}
}

package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReviewTarget(t *testing.T) {
	cases := []struct{ key, branch, prefix, want string }{
		{"k", "orch/feature", "orch/", "feature"},
		{"k", "other/feature", "orch/", "other/feature"},
		{"k", "", "orch/", "k"},
		{"k", "orch/ünï", "orch/", "ünï"},
	}
	for _, test := range cases {
		if got := handlers.XReviewTarget(test.key, test.branch, test.prefix); got != test.want {
			t.Fatalf("reviewTarget(%q, %q, %q) = %q, want %q", test.key, test.branch, test.prefix, got, test.want)
		}
	}
}

func TestActOnWorktreeHereWithoutAWorktree(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "agent-a", orchd.Optional[string]{})
	here := types.HereAgent{ID: "agent-a", Host: "host-a"}
	_, err := handlers.XActOnWorktreeHere(ctx, db, types.WorktreeConfig{}, here, "review", run.Exec)
	expectError(t, err, "agent-a has no worktree on this host")
}

func TestRemoveEmptyWorktreeHereWithoutAWorktree(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	db := state.Store.Get()
	leaseTestAgent(t, ctx, db, "agent-a", orchd.Optional[string]{})
	got, err := handlers.XRemoveEmptyWorktreeHere(ctx, db, types.WorktreeConfig{}, types.HereAgent{ID: "agent-a", Host: "host-a"}, run.Exec)
	if err != nil || got != "none" {
		t.Fatalf("RemoveEmptyWorktreeHere = %q, %v", got, err)
	}
}

func TestReviewsOfEmptyStore(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	got, err := handlers.ReviewsOf(ctx, state, run.Exec)
	if err != nil || len(got.Reviews) != 0 {
		t.Fatalf("ReviewsOf = %+v, %v", got, err)
	}
}

func TestPeerWorktreeHandlerRefusesWithoutAPeer(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	handler := handlers.PeerWorktreeHandler(state, run.Exec)
	if _, err := handler(ctx, wire.PeerWorktreeParams{Key: "agent-a", Action: "review"}, nil, types.RpcRequestContext{}); err == nil {
		t.Fatal("a request with no peer was served")
	}
}

func TestAgentWorktreeUnknownAgent(t *testing.T) {
	ctx, state := hostTestState(t)
	if _, err := handlers.AgentWorktree(ctx, state, wire.AgentWorktreeParams{Key: "ghost", Action: "review"}, run.Exec); err == nil {
		t.Fatal("an unknown agent's worktree was acted on")
	}
}

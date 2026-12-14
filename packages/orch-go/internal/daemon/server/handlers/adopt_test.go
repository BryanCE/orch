package handlers

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestAdoptPaneAgentRefusesAPaneOrchCannotRead(t *testing.T) {
	ctx, state := servertest.IdleState(t, t.TempDir())
	_, err := AdoptPaneAgent(ctx, state, wire.AdoptAgentParams{Name: "found", BackendId: "no-such-backend"})
	expectError(t, err, "cannot adopt found: it sits in no pane orch can read, so orch cannot watch it. Spawn it with orch instead.")
}

func TestAdoptedWorktree(t *testing.T) {
	got := adoptedWorktree(orchd.AgentWorktree{Path: "/w", Branch: "b", Base: "main", Provider: "git"})
	if got.Path != "/w" || got.Branch != "b" || got.Base != "main" || string(got.Provider) != "git" {
		t.Fatalf("adoptedWorktree = %+v", got)
	}
}

package handlers

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCoversAgentMissing(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	covered, err := CoversAgent(ctx, db, []types.Role{types.RoleOrch}, types.AgentId("missing"))
	if err != nil {
		t.Fatal(err)
	}
	if covered {
		t.Fatal("missing agent was covered")
	}
}

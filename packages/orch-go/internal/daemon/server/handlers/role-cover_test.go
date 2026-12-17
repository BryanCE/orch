package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCoversAgentMissing(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	covered, err := handlers.CoversAgent(ctx, db, []types.Role{types.RoleOrch}, types.AgentId("missing"))
	if err != nil {
		t.Fatal(err)
	}
	if covered {
		t.Fatal("missing agent was covered")
	}
}

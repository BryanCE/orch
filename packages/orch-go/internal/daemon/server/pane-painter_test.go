package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCreatePanePainterSkipsAgentWithoutLocalPane(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	}()
	paint := CreatePanePainter(ctx, registry.NewRegistryOf(), types.OrchDir("/unused"), db)
	if err := paint("missing-agent", types.PaneStatusSnapshot{State: "working"}); err != nil {
		t.Fatal(err)
	}
}

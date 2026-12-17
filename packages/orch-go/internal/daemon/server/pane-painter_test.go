package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCreatePanePainterSkipsAgentWithoutLocalPane(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(t.Context()); err != nil {
			t.Errorf("close store: %v", err)
		}
	}()
	paint := server.CreatePanePainter(ctx, hoststest.Here(t), registry.NewRegistryOf(), db, nil)
	if err := paint("missing-agent", types.PaneStatusSnapshot{State: "working"}); err != nil {
		t.Fatal(err)
	}
}

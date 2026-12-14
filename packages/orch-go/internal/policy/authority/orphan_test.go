package authority

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOrphanParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, call := range parity.Calls(t, "scripts/parity/policy/orphan.ts", dir) {
		switch call.Fn {
		case "isOrphan":
			input := parity.Arg[struct {
				ID        string  `json:"id"`
				SpawnedBy *string `json:"spawnedBy"`
			}](t, call, 0)
			got, err := IsOrphan(ctx, testprobe.Process{}, db, types.AgentRow{ID: input.ID, SpawnedBy: input.SpawnedBy})
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "orphanAgents":
			got, err := OrphanAgents(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

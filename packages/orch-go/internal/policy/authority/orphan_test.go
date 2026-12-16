package authority_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOrphanParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	for _, call := range parity.Calls(t, "scripts/parity/policy/orphan.ts", dir) {
		switch call.Fn {
		case "isOrphan":
			input := parity.Arg[struct {
				ID        types.AgentId          `json:"id"`
				SpawnedBy orchd.Optional[string] `json:"spawnedBy"`
			}](t, call, 0)
			got, err := authority.IsOrphan(ctx, processplace.NewLiveness(testprobe.Process{}, handle), db, types.AgentRow{ID: input.ID, SpawnedBy: input.SpawnedBy})
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "orphanAgents":
			got, err := authority.OrphanAgents(ctx, processplace.NewLiveness(testprobe.Process{}, handle), db)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

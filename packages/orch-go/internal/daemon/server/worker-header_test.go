package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMergeWorkerHeaderContextUsesSourceSpreadOrder(t *testing.T) {
	callerCwd := "/caller"
	storedOut := "/stored"
	extraOut := "/extra"
	gated := []string{"go test"}
	entries := []types.PromptEntry{"project rule"}
	got := server.MergeWorkerHeaderContext(
		orchd.WorkerCallerContext{Cwd: callerCwd, MaySpawn: true},
		types.WorkerHeaderContext{ReadOnly: &types.ReadOnly{Out: orchd.Some(storedOut)}},
		types.WorkerHeaderContext{ReadOnly: &types.ReadOnly{Out: orchd.Some(extraOut)}},
		types.WorkerRules{GatedCommands: gated},
		entries,
	)
	if got.Cwd != callerCwd || !got.MaySpawn {
		t.Fatalf("caller context not retained: %#v", got.WorkerCallerContext)
	}
	if got.ReadOnly == nil || !got.ReadOnly.Out.Set || got.ReadOnly.Out.Value != extraOut {
		t.Fatalf("extra context did not override stored context: %#v", got.ReadOnly)
	}
	if len(got.GatedCommands) != 1 || got.GatedCommands[0] != gated[0] {
		t.Fatalf("worker rules missing: %#v", got.WorkerRules)
	}
	if len(got.AppendedEntries) != 1 || got.AppendedEntries[0] != entries[0] {
		t.Fatalf("appended entries missing: %#v", got.AppendedEntries)
	}
}

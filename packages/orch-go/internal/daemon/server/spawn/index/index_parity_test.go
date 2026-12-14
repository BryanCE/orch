package index_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestJoinSpawnedParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/index.ts", t.TempDir())
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "joinSpawned":
				results := parity.Arg[[]index.SpawnedFleet](t, call, 0)
				notes := parity.Arg[[]string](t, call, 1)
				got, err := index.JoinSpawned(results, notes)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

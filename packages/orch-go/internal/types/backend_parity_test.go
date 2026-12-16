package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestBackendConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/backend.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "PLEXER_IDS":
				parity.Same(t, call, []types.BackendId{types.BackendIdHerdr, types.BackendIdTmux, types.BackendIdOrca})
			case "BACKEND_IDS":
				parity.Same(t, call, orchd.BackendIdValues)
			case "TILE_FIRST_SPLITS":
				parity.Same(t, call, []types.TileFirstSplit{types.TileFirstSplitRows, types.TileFirstSplitColumns, types.TileFirstSplitLongestEdge})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

package types

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestBackendConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/backend.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "PLEXER_IDS":
				parity.Same(t, call, []BackendId{BackendIdHerdr, BackendIdTmux, BackendIdOrca})
			case "BACKEND_IDS":
				parity.Same(t, call, orchd.BackendIdValues)
			case "TILE_FIRST_SPLITS":
				parity.Same(t, call, []TileFirstSplit{tileFirstSplitRows, tileFirstSplitColumns, tileFirstSplitLongestEdge})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

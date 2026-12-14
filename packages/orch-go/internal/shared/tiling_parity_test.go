package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTilingParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/tiling.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "planTilePlacement":
				layout := parity.Arg[BackendGroupLayout](t, call, 0)
				policy := parity.Arg[string](t, call, 1)
				parity.Same(t, call, PlanTilePlacement(layout, policy))
			case "openingPlacement":
				policy := parity.Arg[string](t, call, 0)
				parity.Same(t, call, OpeningPlacement(policy))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

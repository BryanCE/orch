package control

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPaneBoundaryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/control/pane-boundary.ts") {
		parity.Same(t, call, PaneBoundary(
			parity.Arg[string](t, call, 0),
			parity.Arg[string](t, call, 1),
			parity.Arg[*any](t, call, 2),
			parity.Arg[bool](t, call, 3),
		))
	}
}

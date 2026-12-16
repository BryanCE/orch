package composition

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCompositionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/setup/composition.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "resolveModelAssignments":
				flags := parity.Arg[[]string](t, call, 0)
				harnesses := parity.Arg[[]types.AdapterId](t, call, 1)
				got, err := ResolveModelAssignments(flags, harnesses)
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				parity.Same(t, call, got)
			case "compositionUnrecorded":
				current := parity.Arg[*types.OrchSettings](t, call, 0)
				parity.Same(t, call, CompositionUnrecorded(current))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

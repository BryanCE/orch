package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSpaceParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/space.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "spaceOfIn":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				id := parity.Arg[*string](t, call, 1)
				parity.Same(t, call, SpaceOfIn(views)(id))
			case "sameSpace":
				a := orchd.OfPointer(parity.Arg[*string](t, call, 0))
				b := orchd.OfPointer(parity.Arg[*string](t, call, 1))
				parity.Same(t, call, SameSpace(a, b))
			case "withinSpaceCeiling":
				agentSpace := parity.Arg[string](t, call, 0)
				ceiling := parity.Arg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, WithinSpaceCeiling(agentSpace, ceiling))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

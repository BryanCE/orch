package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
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
				id := parity.Arg[string](t, call, 1)
				parity.Same(t, call, shared.SpaceOfIn(views)(id))
			case "sameSpace":
				a := parity.Arg[orchd.Optional[string]](t, call, 0)
				b := parity.Arg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, shared.SameSpace(a, b))
			case "withinSpaceCeiling":
				agentSpace := parity.Arg[string](t, call, 0)
				ceiling := parity.Arg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, shared.WithinSpaceCeiling(agentSpace, ceiling))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

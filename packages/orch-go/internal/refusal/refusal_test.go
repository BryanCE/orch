package refusal

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestRefusalParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/refusal.ts") {
		switch c.Fn {
		case "die":
			parity.Same(t, c, Die(parity.Arg[string](t, c, 0)))
		case "ambiguousTargetRefusal":
			parity.Same(t, c, AmbiguousTargetRefusal(parity.Arg[string](t, c, 0), parity.Arg[[]types.AmbiguousCandidate](t, c, 1)))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

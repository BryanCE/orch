package refusal_test

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestRefusalParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/refusal.ts") {
		switch c.Fn {
		case "die":
			parity.SameError(t, c, refusal.Die(parity.Arg[string](t, c, 0)))
		case "ambiguousTargetRefusal":
			// The TypeScript result is the CommandRefusal object: only its own enumerable field, name, is recorded.
			err := refusal.AmbiguousTargetRefusal(parity.Arg[string](t, c, 0), parity.Arg[[]types.AmbiguousCandidate](t, c, 1))
			var refused refusal.CommandRefusal
			if !errors.As(err, &refused) {
				t.Errorf("ambiguousTargetRefusal: got %T, want CommandRefusal", err)
			}
			parity.Same(t, c, map[string]string{"name": "CommandRefusal"})
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

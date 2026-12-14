package types

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCouncilConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/council.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "COUNCIL_NAME":
				parity.Same(t, call, councilName.String())
			case "COUNCIL_CONTEXTS":
				parity.Same(t, call, []CouncilContext{councilContextKeep, CouncilContextFresh})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

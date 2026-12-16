package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCouncilConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/council.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "COUNCIL_NAME":
				parity.Same(t, call, types.CouncilName.String())
			case "COUNCIL_CONTEXTS":
				parity.Same(t, call, []types.CouncilContext{types.CouncilContextKeep, types.CouncilContextFresh})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

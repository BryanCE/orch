package held_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHeldKeyOfParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/held/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "heldKeyOf":
				adapter := parity.Arg[types.AgentAdapter](t, call, 0)
				opts := parity.Arg[types.BackendSpawnOpts](t, call, 1)
				key, err := held.HeldKeyOf(adapter, opts)
				if err != nil {
					parity.SameError(t, call, err)
				} else {
					parity.Same(t, call, key)
				}
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

package admission_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTabCapacityParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/admission.ts")
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "assertTabCapacity":
				settings := parity.Arg[types.OrchSettings](t, call, 0)
				tab := parity.Arg[string](t, call, 1)
				occupied := parity.Arg[int64](t, call, 2)
				requested := parity.Arg[int64](t, call, 3)
				got := admission.AssertTabCapacity(settings, tab, occupied, requested)
				parity.SameError(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

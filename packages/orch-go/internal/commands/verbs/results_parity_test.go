package verbs

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHumanResultParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/results.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "humanResult":
				payload := parity.Arg[any](t, call, 0)
				parity.Same(t, call, HumanResult(payload))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

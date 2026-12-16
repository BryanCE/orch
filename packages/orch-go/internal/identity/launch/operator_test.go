package launch_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestOperatorParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/operator.ts") {
		switch testCall.Fn {
		case "OPERATOR_HARNESS_ID":
			parity.Same(t, testCall, launch.OperatorHarnessId)
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}

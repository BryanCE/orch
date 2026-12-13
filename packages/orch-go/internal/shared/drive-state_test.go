package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDriveStateConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/drive-state.ts") {
		switch call.Fn {
		case "NO_ORCH_DRIVER":
			parity.Same(t, call, NoOrchDriver)
		case "DEAD_HOLDER_DRIVER":
			parity.Same(t, call, DeadHolderDriver)
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

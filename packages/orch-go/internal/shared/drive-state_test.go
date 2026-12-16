package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDriveStateConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/drive-state.ts") {
		switch call.Fn {
		case "NO_ORCH_DRIVER":
			parity.Same(t, call, shared.NoOrchDriver)
		case "DEAD_HOLDER_DRIVER":
			parity.Same(t, call, shared.DeadHolderDriver)
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

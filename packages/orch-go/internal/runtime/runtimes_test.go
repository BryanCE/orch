package runtime_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRuntimesParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/runtimes.ts") {
		switch c.Fn {
		case "ORCH_RUNTIMES":
			parity.Same(t, c, orchd.OrchRuntimeValues)
		case "DEFAULT_RUNTIME":
			parity.Same(t, c, runtime.DefaultRuntime)
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

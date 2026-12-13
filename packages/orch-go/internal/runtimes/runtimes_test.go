package runtimes

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestRuntimesParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/runtimes.ts") {
		switch c.Fn {
		case "ORCH_RUNTIMES":
			parity.Same(t, c, OrchRuntimes)
		case "DEFAULT_RUNTIME":
			parity.Same(t, c, DefaultRuntime)
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

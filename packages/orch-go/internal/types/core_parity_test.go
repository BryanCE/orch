package types_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCoreConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/core.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "LOG_LEVELS":
				parity.Same(t, call, orchd.LogLevelValues)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

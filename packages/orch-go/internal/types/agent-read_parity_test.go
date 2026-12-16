package types_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAgentReadConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/agent-read.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "RESULT_SOURCES":
				parity.Same(t, call, orchd.ResultSourceValues)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

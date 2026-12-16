package types_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestQueueConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/queue.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "TASK_STATES":
				parity.Same(t, call, orchd.TaskStateValues)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestCompactionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/compaction.ts") {
		switch call.Fn {
		case "concreteModel":
			parity.Same(t, call, ConcreteModel(parity.Arg[orchd.HarnessModel](t, call, 0)))
		case "withLaunchPoints":
			workers := parity.Arg[workerPolicy](t, call, 0)
			raw := parity.Arg[map[string][]orchd.HarnessModel](t, call, 1)
			parity.Same(t, call, WithLaunchPoints(workers, OfferedModels(raw)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

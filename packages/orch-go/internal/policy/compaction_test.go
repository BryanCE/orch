package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"
)

func TestCompactionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/compaction.ts") {
		switch call.Fn {
		case "concreteModel":
			parity.Same(t, call, policy.ConcreteModel(parity.Arg[orchd.HarnessModel](t, call, 0)))
		case "withLaunchPoints":
			workers := parity.Arg[policy.WorkerPolicy](t, call, 0)
			raw := parity.Arg[map[string][]orchd.HarnessModel](t, call, 1)
			parity.Same(t, call, policy.WithLaunchPoints(workers, policy.OfferedModels(raw)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

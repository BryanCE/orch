package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTuningParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/tuning.ts") {
		switch call.Fn {
		case "noTuning":
			parity.Same(t, call, policy.AgentTuning{})
		case "resolveTuning":
			parity.Same(t, call, policy.ResolveTuning(parity.Arg[policy.TuningRequest](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

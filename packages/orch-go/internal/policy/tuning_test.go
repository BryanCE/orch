package policy

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTuningParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/tuning.ts") {
		switch call.Fn {
		case "noTuning":
			parity.Same(t, call, AgentTuning{})
		case "resolveTuning":
			parity.Same(t, call, ResolveTuning(parity.Arg[TuningRequest](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

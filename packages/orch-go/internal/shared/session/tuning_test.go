package session_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTuningParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/tuning.ts") {
		switch c.Fn {
		case "requestedModel":
			parity.Same(t, c, session.RequestedModel(parity.Arg[types.AgentFlags](t, c, 0)))
		case "resolveTuningOrDie":
			flags := parity.Arg[types.AgentFlags](t, c, 0)
			settings := parity.Arg[types.OrchSettings](t, c, 1)
			harness := parity.Arg[orchd.AdapterId](t, c, 2)
			var pinned *policy.AgentTuning
			if string(c.Args[3]) != "null" {
				value := parity.Arg[policy.AgentTuning](t, c, 3)
				pinned = &value
			}
			got, err := session.ResolveTuningOrDie(flags, settings, harness, pinned)
			if err != nil {
				parity.SameError(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

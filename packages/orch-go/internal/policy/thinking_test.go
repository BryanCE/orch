package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestThinkingParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/thinking.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "isThinkingLevel":
				parity.Same(t, call, policy.IsThinkingLevel(parity.ArgText(t, call, 0)))
			case "splitThinkingSuffix":
				model := parity.Arg[string](t, call, 0)
				parity.Same(t, call, policy.SplitThinkingSuffix(model))
			case "modelShort":
				model := parity.Arg[string](t, call, 0)
				parity.Same(t, call, policy.ModelShort(model))
			case "modelSpec":
				model := parity.Arg[string](t, call, 0)
				thinking := optionalArg[orchd.Optional[string]](t, call, 1)
				parity.Same(t, call, policy.ModelSpec(model, thinking))
			case "resolveThinking":
				input := parity.Arg[policy.ThinkingResolutionInput](t, call, 0)
				parity.Same(t, call, policy.ResolveThinking(input))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

func TestThinkingLevelConstantsMatch(t *testing.T) {
	for _, level := range []orchd.ThinkingLevel{
		orchd.ThinkingLevelOff,
		orchd.ThinkingLevelMinimal,
		orchd.ThinkingLevelLow,
		orchd.ThinkingLevelMedium,
		orchd.ThinkingLevelHigh,
		orchd.ThinkingLevelXhigh,
		orchd.ThinkingLevelMax,
	} {
		if !policy.IsThinkingLevel(string(level)) {
			t.Errorf("expected %q to be a thinking level", level)
		}
	}
}

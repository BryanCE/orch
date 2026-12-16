package council_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/council"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStopParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/stop.ts") {
		switch call.Fn {
		case "councilStop":
			parity.Same(t, call, council.CouncilStop(parity.Arg[council.CouncilSettings](t, call, 0)))
		case "roundMean":
			parity.Same(t, call, council.RoundMean(parity.Arg[[]council.ReviewScore](t, call, 0)))
		case "roundMeans":
			parity.Same(t, call, council.RoundMeans(parity.Arg[[]council.CouncilRoundScore](t, call, 0)))
		case "stopReason":
			parity.Same(t, call, council.StopReason(parity.Arg[council.CouncilStopResult](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[[]council.RoundMeanRecord](t, call, 2)))
		case "stopRule":
			parity.Same(t, call, council.StopRule(parity.Arg[council.CouncilStopResult](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

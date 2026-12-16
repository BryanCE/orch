package council

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStopParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/stop.ts") {
		switch call.Fn {
		case "councilStop":
			parity.Same(t, call, CouncilStop(parity.Arg[CouncilSettings](t, call, 0)))
		case "roundMean":
			parity.Same(t, call, RoundMean(parity.Arg[[]ReviewScore](t, call, 0)))
		case "roundMeans":
			parity.Same(t, call, RoundMeans(parity.Arg[[]CouncilRoundScore](t, call, 0)))
		case "stopReason":
			parity.Same(t, call, StopReason(parity.Arg[CouncilStopResult](t, call, 0), parity.Arg[int](t, call, 1), parity.Arg[[]roundMeanRecord](t, call, 2)).Pointer())
		case "stopRule":
			parity.Same(t, call, StopRule(parity.Arg[CouncilStopResult](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

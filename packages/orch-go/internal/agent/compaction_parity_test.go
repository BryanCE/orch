package agent

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCompactionParity(t *testing.T) {
	for index, call := range parity.Calls(t, "scripts/parity/agent/compaction.ts") {
		t.Run(call.Fn+"/"+string(rune('0'+index)), func(t *testing.T) {
			tokens := parity.Arg[float64](t, call, 0)
			point := parity.Arg[float64](t, call, 1)
			complete := parity.Arg[bool](t, call, 2)
			harness := &bridgeHarness{handlers: map[string]types.HarnessEventHandler{}}
			var tuned orchd.TunedSettings
			tuned.Workers.CompactAtTokens = map[string]map[string]int64{"pi": {"p/m": int64(point)}}
			settings := compactionSettings{settings: bridgeSettings{tuned: tuned}}
			RegisterCompaction(compactionHarness{harness: harness}, "pi", settings.CompactAtTokens)
			handler := harness.handlers["turn_end"]
			usage := types.HarnessContextUsage{Tokens: orchd.Some(tokens)}
			ctx := &bridgeContext{model: &types.HarnessResolvedModel{Provider: "p", ID: "m"}, usage: &usage}
			for range 2 {
				handler(nil, ctx)
				if complete && len(ctx.compacts) > 0 {
					ctx.compacts[len(ctx.compacts)-1].OnComplete()
				}
			}
			parity.Same(t, call, len(ctx.compacts))
		})
	}
}

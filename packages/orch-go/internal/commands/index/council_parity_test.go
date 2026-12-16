package index_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRenderScoresParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/council.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			if call.Fn != "renderScores" {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			scores := parity.Arg[orchd.CouncilScoresResult](t, call, 0)
			got, err := index.RenderScores(scores)
			if err != nil {
				parity.SameError(t, call, err)
				return
			}
			parity.Same(t, call, got)
		})
	}
}

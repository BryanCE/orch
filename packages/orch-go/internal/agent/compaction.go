// Package agent contains agent-session helpers.
package agent

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// currentModel identifies the current model.
type currentModel struct {
	Provider string
	ID       types.ModelId
}

// registerCompaction compacts once a turn ends at or past the configured point, which compactAt reads for
// a harness and model.
func registerCompaction(harness compactionHarness, agentID types.AgentId, compactAt func(agentID types.AgentId, model string) orchd.Optional[float64]) {
	compacting := false
	harness.onTurnEnd(func(ctx compactionContext) {
		if compacting || !ctx.Compact() {
			return
		}
		model := ctx.Model()
		if model == nil {
			return
		}
		point := compactAt(agentID, model.Provider+"/"+string(model.ID))
		tokens := ctx.tokens()
		if !point.Set || !tokens.Set || tokens.Value < point.Value {
			return
		}
		compacting = true
		ctx.requestCompact(func() { compacting = false })
	})
}

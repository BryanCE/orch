// Package agent contains agent-session helpers.
package agent

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// Model identifies the current model.
type Model struct {
	Provider string
	ID       string
}

// RegisterCompaction compacts once a turn ends at or past the configured point, which compactAt reads for
// a harness and model.
func RegisterCompaction(harness compactionHarness, agentID string, compactAt func(agentID, model string) orchd.Optional[float64]) {
	compacting := false
	harness.OnTurnEnd(func(ctx compactionContext) {
		if compacting || !ctx.Compact() {
			return
		}
		model := ctx.Model()
		if model == nil {
			return
		}
		point := compactAt(agentID, model.Provider+"/"+model.ID)
		tokens := ctx.Tokens()
		if !point.Set || !tokens.Set || tokens.Value < point.Value {
			return
		}
		compacting = true
		ctx.RequestCompact(func() { compacting = false })
	})
}

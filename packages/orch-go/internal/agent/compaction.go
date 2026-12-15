// Package agent contains agent-session helpers.
package agent

// Model identifies the current model.
type Model struct {
	Provider string
	ID       string
}

// Settings provides the model-specific compaction threshold.
type Settings interface {
	CompactAtTokens(agentID, model string) *float64
}

// RegisterCompaction compacts once a turn ends at or past the configured point.
func RegisterCompaction(harness compactionHarness, agentID string, settings Settings) {
	compacting := false
	harness.OnTurnEnd(func(ctx compactionContext) {
		if compacting || !ctx.Compact() {
			return
		}
		model := ctx.Model()
		if model == nil {
			return
		}
		point := settings.CompactAtTokens(agentID, model.Provider+"/"+model.ID)
		tokens := ctx.Tokens()
		if point == nil || tokens == nil || *tokens < *point {
			return
		}
		compacting = true
		ctx.RequestCompact(func() { compacting = false })
	})
}

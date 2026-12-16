// The in-agent wiring every harness with an extension host gets: pane HUD state, the presence
// binding, and the tool layer. The orchestrator seat is the composition root's.
//
// This file names no harness. What a harness calls itself and which event means
// "this run settled" arrive as its identity, so adding one is a composition root
// that passes different values, never a second copy of this wiring, which is the
// pair code CLAUDE.md Rule 9 forbids.
package agent

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// hashLength is the number of hex characters kept from the extension file digest.
const hashLength = 12

// hashExtensionFile is the digest of the extension file. It must stay byte-identical to
// computeCodeHash in src/daemon/lifecycle.ts; doctor compares the two.
func hashExtensionFile(file string) (string, error) {
	return shared.CodeHash(file, hashLength)
}

// harnessBridge is what a composition root gets from a harness session.
type harnessBridge struct {
	presence *agentPresence
	worker   bool
}

// ownKey is the key this session reports under, or nil until it has one.
func (b harnessBridge) ownKey() *string {
	b.presence.mu.Lock()
	defer b.presence.mu.Unlock()
	if b.presence.State.Key == "" {
		return nil
	}
	key := b.presence.State.Key
	return &key
}

// Worker reports whether this session was launched as a worker.
func (b harnessBridge) Worker() bool { return b.worker }

// compactionHarness shows a harness's turn-end event to the compaction watcher.
type compactionHarness struct{ harness types.HarnessApi }

// onTurnEnd runs the handler as each turn ends.
func (h compactionHarness) onTurnEnd(handler func(compactionContext)) {
	h.harness.On("turn_end", func(_ context.Context, _ json.RawMessage, ctx types.HarnessContext) json.RawMessage {
		handler(compactionContext{ctx: ctx})
		return nil
	})
}

// compactionContext shows one harness context to the compaction watcher.
type compactionContext struct{ ctx types.HarnessContext }

// Model is the model the session runs now, or nil when it has none.
func (c compactionContext) Model() *currentModel {
	model := c.ctx.Model()
	if model == nil {
		return nil
	}
	return &currentModel{Provider: model.Provider, ID: model.ID}
}

// Compact is true: a harness context can always be asked to compact.
func (c compactionContext) Compact() bool { return true }

// tokens is the size of the session's context now, or absent when unknown.
func (c compactionContext) tokens() orchd.Optional[float64] {
	usage := c.ctx.GetContextUsage()
	if usage == nil {
		return orchd.Optional[float64]{}
	}
	return usage.Tokens
}

// requestCompact asks the harness to compact, and calls onSettle when it finishes or fails.
func (c compactionContext) requestCompact(onSettle func()) {
	c.ctx.Compact(types.HarnessCompactOptions{OnComplete: onSettle, OnError: func(error) { onSettle() }})
}

// compactionSettings reads the compaction point of a harness and model from the effective settings.
type compactionSettings struct{ settings types.SettingsManager }

// compactAtTokens is the point for the agent's harness and the concrete model, or absent to keep the harness default.
func (s compactionSettings) compactAtTokens(agentID types.AgentId, model string) orchd.Optional[float64] {
	point, ok := s.settings.Effective().Workers.CompactAtTokens[string(agentID)][model]
	return orchd.Maybe(float64(point), ok)
}

package entities

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var PresenceByID = presenceByID

type TargetPlace = targetPlace

var MatchInPool = matchInPool

var NameHolders = nameHolders

var AgentTargetMatches = agentTargetMatches
var EntitySpace = entitySpace
var ResolveAgentView = resolveAgentView
var ScopeEntitiesToSpaceFor = scopeEntitiesToSpaceFor

func (c *Census) EnabledBackends(settings types.OrchSettings) []registry.Backend {
	return c.enabledBackends(settings)
}

func (c *Census) HeldCensus(ctx context.Context, db *store.Store, settings types.OrchSettings, views map[string]orchd.AgentView) (censusSnapshot, error) {
	return c.heldCensus(ctx, db, settings, views)
}

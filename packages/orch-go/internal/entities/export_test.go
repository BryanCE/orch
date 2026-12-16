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

var NaturalPaneOrder = naturalPaneOrder
var UTF16Less = utf16Less
var ConfirmedHandle = confirmedHandle
var HandleString = handleString
var HandlesByKey = handlesByKey
var EntityFromBackendTarget = entityFromBackendTarget
var PresenceOnlyEntity = presenceOnlyEntity
var EntitiesFromStore = entitiesFromStore

type CensusSnapshot = censusSnapshot

// FleetFixture is the fleet a test builds: each field is one of the fleet's own.
type FleetFixture struct {
	Views        map[string]orchd.AgentView
	Order        []orchd.AgentView
	Presence     map[string]orchd.PresenceEntry
	PresenceByID map[string]orchd.PresenceEntry
	Census       CensusSnapshot
}

func NewFleet(fixture FleetFixture) fleet {
	return fleet{views: fixture.Views, order: fixture.Order, presence: fixture.Presence, presenceByID: fixture.PresenceByID, census: fixture.Census}
}

func (c *Census) EnabledBackends(settings types.OrchSettings) []registry.Backend {
	return c.enabledBackends(settings)
}

func (c *Census) HeldCensus(ctx context.Context, db *store.Store, settings types.OrchSettings, views map[string]orchd.AgentView) (censusSnapshot, error) {
	return c.heldCensus(ctx, db, settings, views)
}

func (c *Census) ClearHeld() {
	c.clearHeld()
}

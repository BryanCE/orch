// Package entities resolves agent lifecycle targets against inventory and presence.
package entities

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// herePanes is the pane of every agent that runs here, by id (herePanes). An agent on another
// host has no pane here, so no handle addresses it.
type herePanes map[string]store.AgentPane

// agentTargetMatches reports whether target names the agent by its id, mutable name, or current
// pane handle when it runs here. Only the id is identity; the other two are lookups, and the
// handle is environment — it changes when the agent moves.
func agentTargetMatches(view orchd.AgentView, panes herePanes, target string) bool {
	pane, ok := panes[view.Id]
	return view.Id == target || view.Name == target || ok && pane.Handle.Set && pane.Handle.Value == target
}

// resolveAgentView resolves a target against composed agent views, preferring live matches and
// refusing an ambiguous target.
func resolveAgentView(views []orchd.AgentView, panes herePanes, presence map[string]orchd.PresenceEntry, target string) (*orchd.AgentView, error) {
	return oneTarget(views, target,
		func(view orchd.AgentView) bool {
			return agentTargetMatches(view, panes, target) || shared.AddressOf(view, presence) == target
		},
		func(view orchd.AgentView) bool {
			entry, found := presence[view.Id]
			return !found || entry.Liveness != "dead"
		},
		func(view orchd.AgentView) types.AmbiguousCandidate {
			return types.AmbiguousCandidate{Key: view.Id, Name: orchd.Some(view.Name)}
		},
	)
}

// oneTarget is the item a target names: the live matches when any are live, else every match. None
// is nil, and two or more is an ambiguity refusal naming each.
func oneTarget[T any](items []T, target string, matches func(T) bool, live func(T) bool, candidate func(T) types.AmbiguousCandidate) (*T, error) {
	found := targetMatches(items, matches, live)
	if len(found) > 1 {
		candidates := make([]types.AmbiguousCandidate, 0, len(found))
		for _, item := range found {
			candidates = append(candidates, candidate(item))
		}
		return nil, refusal.AmbiguousTargetRefusal(target, candidates)
	}
	if len(found) == 0 {
		return nil, nil
	}
	return &found[0], nil
}

func targetMatches[T any](items []T, matches func(T) bool, live func(T) bool) []T {
	all := make([]T, 0)
	active := make([]T, 0)
	for _, item := range items {
		if !matches(item) {
			continue
		}
		all = append(all, item)
		if live(item) {
			active = append(active, item)
		}
	}
	if len(active) > 0 {
		return active
	}
	return all
}

// targetResolution is one resolution step's answer: the inventory row it found, the composed
// agent it found, or neither. Both halves travel together because a step can learn one without
// the other.
type targetResolution struct {
	ent  *orchd.Entity
	view *orchd.AgentView
}

// DirectEntity finds a direct inventory hit by key, pane id, or name. A live row beats a dead
// one; two live rows is an ambiguity, never a guess.
func directEntity(entities []orchd.Entity, target string) (*orchd.Entity, error) {
	return oneTarget(entities, target,
		func(entity orchd.Entity) bool {
			return entity.Key == target || entity.PaneId.Set && entity.PaneId.Value == target || entity.Name.Set && entity.Name.Value == target
		},
		func(entity orchd.Entity) bool {
			return entity.Presence == nil || entity.Presence.Liveness != "dead"
		},
		func(entity orchd.Entity) types.AmbiguousCandidate {
			return types.AmbiguousCandidate{Key: entity.Key, Name: entity.Name, Detail: entity.TabLabel}
		},
	)
}

// CanonicalForStalePane prefers the bridge's canonical presence identity for a pane whose
// registry handle is stale.
func canonicalForStalePane(entities []orchd.Entity, entity orchd.Entity) *orchd.Entity {
	paneID := entity.PaneId
	if shared.IsAgentId(entity.Key) || !paneID.Set {
		return nil
	}
	for _, candidate := range entities {
		if shared.IsAgentId(candidate.Key) && candidate.PaneId.Set && candidate.PaneId.Value == paneID.Value {
			return &candidate
		}
	}
	return nil
}

func resolveFromInventory(entities []orchd.Entity, views map[string]orchd.AgentView, panes herePanes, target string) (targetResolution, error) {
	entity, err := directEntity(entities, target)
	if err != nil || entity == nil {
		return targetResolution{}, err
	}
	view := shared.ViewForKey(views, entity.Key)
	canonical := canonicalForStalePane(entities, *entity)
	if canonical == nil {
		return targetResolution{ent: entity, view: view}, nil
	}
	if view == nil {
		for _, row := range views {
			pane, hasPane := panes[row.Id]
			if hasPane && pane.Handle.Set && entity.PaneId.Set && pane.Handle.Value == entity.PaneId.Value || row.Name == target {
				copy := row
				view = &copy
				break
			}
		}
	}
	return targetResolution{ent: canonical, view: view}, nil
}

func resolveFromViews(entities []orchd.Entity, views map[string]orchd.AgentView, panes herePanes, presence map[string]orchd.PresenceEntry, target string) (targetResolution, error) {
	ordered := make([]orchd.AgentView, 0, len(views))
	for _, view := range views {
		ordered = append(ordered, view)
	}
	found, err := resolveAgentView(ordered, panes, presence, target)
	if err != nil || found == nil {
		return targetResolution{}, err
	}
	address := shared.AddressOf(*found, presence)
	pane, hasPane := panes[found.Id]
	var handle orchd.Optional[string]
	if hasPane {
		handle = pane.Handle
	}
	return targetResolution{ent: soleLinkedEntity(entities, address, handle, found.Name), view: found}, nil
}

// soleLinkedEntity is the one entity that belongs to the view at address, pane handle or name; nil when
// no entity or more than one matches.
func soleLinkedEntity(entities []orchd.Entity, address string, handle orchd.Optional[string], name string) *orchd.Entity {
	var linked *orchd.Entity
	count := 0
	for _, candidate := range entities {
		if entityLinksView(candidate, address, handle, name) {
			copy := candidate
			linked = &copy
			count++
		}
	}
	if count != 1 {
		return nil
	}
	return linked
}

// entityLinksView reports whether an entity is the view at address, sharing its pane handle or its name.
func entityLinksView(candidate orchd.Entity, address string, handle orchd.Optional[string], name string) bool {
	return candidate.Key == address || handle.Set && candidate.PaneId.Set && candidate.PaneId.Value == handle.Value || candidate.Name.Set && candidate.Name.Value == name
}

func entityFromView(view orchd.AgentView, pane *store.AgentPane, presence map[string]orchd.PresenceEntry) orchd.Entity {
	var paneID, backend orchd.Optional[string]
	if pane != nil {
		paneID = pane.Handle
		backend = pane.Plexer
	}
	var pres *orchd.PresenceEntry
	if entry, ok := presence[view.Id]; ok {
		pres = &entry
	}
	return orchd.Entity{
		Key: shared.AddressOf(view, presence), PaneId: paneID, Managed: true, Name: orchd.Some(view.Name),
		Ended: view.EndedAt.Set, Agent: orchd.Some(view.HarnessId), Focused: false,
		Backend: backend, Presence: pres, PresenceOnly: true,
		Space: view.Environment.Space, Host: view.Environment.Host,
	}
}

// LifecycleHandle is the address orch reaches this agent by: its pane here, else the pane the
// inventory listed, else its identity. Process signaling is owned by the environment's process
// role, never a command-level pid handle.
func lifecycleHandle(entity orchd.Entity, pane *store.AgentPane) string {
	if pane != nil && pane.Handle.Set {
		return pane.Handle.Value
	}
	if entity.PaneId.Set {
		return entity.PaneId.Value
	}
	return entity.Key
}

// LifecycleResolution is what orchd resolves a lifecycle target to, for its own use. Only
// entity, key and view reach a caller; where the agent runs reaches it as a place, never as a backend.
type LifecycleResolution struct {
	Entity    orchd.Entity           `json:"entity"`
	Key       string                 `json:"key"`
	View      *orchd.AgentView       `json:"view"`
	BackendID orchd.Optional[string] `json:"backendId"`
	Handle    string                 `json:"handle"`
}

// ErrorValue returns a zero result with the supplied error.
func ErrorValue[T any](err error) (T, error) {
	var zero T
	return zero, err
}

// LifecycleResolutionFor resolves a lifecycle target from inventory, presence and caller authority.
func LifecycleResolutionFor(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book, settings types.OrchSettings, credential orchd.Caller, target string) (LifecycleResolution, error) {
	allViews, err := presence.SpawnedRecords(ctx, db)
	if err != nil {
		return LifecycleResolution{}, err
	}
	views, err := callerViewsFor(ctx, thisHost, db, credential, allViews)
	if err != nil {
		return LifecycleResolution{}, err
	}
	loadedEntries, err := book.PresenceList(ctx)
	if err != nil {
		return LifecycleResolution{}, err
	}
	presence := shared.IndexPresenceByID(loadedEntries)
	panes, err := processplace.HerePanes(ctx, thisHost, db, mapKeys(views))
	if err != nil {
		return LifecycleResolution{}, err
	}
	entities, err := BuildEntities(ctx, thisHost, db, book, settings, NewCensus(backends), BuildEntitiesOptions{SkipBackends: true})
	if err != nil {
		return LifecycleResolution{}, err
	}
	filtered, err := callerEntitiesFor(ctx, thisHost, db, credential, entities)
	if err != nil {
		return LifecycleResolution{}, err
	}
	composed, err := resolveComposedTarget(filtered, views, panes, presence, target)
	if err != nil {
		return LifecycleResolution{}, err
	}
	entity := entityForResolution(composed, panes, presence)
	if entity == nil {
		return LifecycleResolution{}, refuseForeignTarget(target)
	}
	allowed, err := callerMayResolveFor(ctx, thisHost, db, credential, *entity)
	if err != nil {
		return LifecycleResolution{}, err
	}
	if !allowed {
		return LifecycleResolution{}, refuseForeignTarget(target)
	}
	view := viewForResolution(composed, views)
	pane := paneForView(panes, view)
	backendID := paneBackend(pane, entity.Backend)
	return LifecycleResolution{Entity: *entity, Key: entity.Key, View: view, BackendID: backendID, Handle: lifecycleHandle(*entity, pane)}, nil
}

// callerViewsFor keeps the views the caller may resolve.
func callerViewsFor(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, allViews map[string]orchd.AgentView) (map[string]orchd.AgentView, error) {
	views := make(map[string]orchd.AgentView)
	for key, view := range allViews {
		allowed, err := callerMayResolveFor(ctx, thisHost, db, credential, orchd.Entity{Key: key})
		if err != nil {
			return nil, err
		}
		if allowed {
			views[key] = view
		}
	}
	return views, nil
}

// callerEntitiesFor keeps the entities the caller may resolve.
func callerEntitiesFor(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, entities []orchd.Entity) ([]orchd.Entity, error) {
	filtered := make([]orchd.Entity, 0, len(entities))
	for _, entity := range entities {
		allowed, err := callerMayResolveFor(ctx, thisHost, db, credential, entity)
		if err != nil {
			return nil, err
		}
		if allowed {
			filtered = append(filtered, entity)
		}
	}
	return filtered, nil
}

// resolveComposedTarget resolves a target from inventory, falling back to the agent views when the
// inventory has no entity for it.
func resolveComposedTarget(filtered []orchd.Entity, views map[string]orchd.AgentView, panes herePanes, presence map[string]orchd.PresenceEntry, target string) (targetResolution, error) {
	inventory, err := resolveFromInventory(filtered, views, panes, target)
	if err != nil {
		return targetResolution{}, err
	}
	if inventory.ent != nil {
		return inventory, nil
	}
	return resolveFromViews(filtered, views, panes, presence, target)
}

// viewForResolution is the view a resolution names, or the one held under its entity's key.
func viewForResolution(composed targetResolution, views map[string]orchd.AgentView) *orchd.AgentView {
	if composed.view != nil || composed.ent == nil {
		return composed.view
	}
	return shared.ViewForKey(views, composed.ent.Key)
}

// entityForResolution is the entity a resolution names, built from its view when it has none; nil when
// the resolution names neither.
func entityForResolution(composed targetResolution, panes herePanes, presence map[string]orchd.PresenceEntry) *orchd.Entity {
	if composed.ent != nil {
		return composed.ent
	}
	if composed.view == nil {
		return nil
	}
	built := entityFromView(*composed.view, paneForView(panes, composed.view), presence)
	return &built
}

// paneForView is the pane listed for a view, or nil when there is no view or no pane.
func paneForView(panes herePanes, view *orchd.AgentView) *store.AgentPane {
	if view == nil {
		return nil
	}
	if found, ok := panes[view.Id]; ok {
		return &found
	}
	return nil
}

func mapKeys(views map[string]orchd.AgentView) []string {
	keys := make([]string, 0, len(views))
	for key := range views {
		keys = append(keys, key)
	}
	return keys
}

func paneBackend(pane *store.AgentPane, fallback orchd.Optional[string]) orchd.Optional[string] {
	if pane != nil && pane.Plexer.Set {
		return pane.Plexer
	}
	return fallback
}

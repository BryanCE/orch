// Package entities resolves agent lifecycle targets against inventory and presence.
package entities

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HerePanes is the pane of every agent that runs here, by id (herePanes). An agent on another
// host has no pane here, so no handle addresses it.
type HerePanes map[string]store.AgentPane

// AgentTargetMatches reports whether target names the agent by its id, mutable name, or current
// pane handle when it runs here. Only the id is identity; the other two are lookups, and the
// handle is environment — it changes when the agent moves.
func AgentTargetMatches(view orchd.AgentView, panes HerePanes, target string) bool {
	pane, ok := panes[view.Id]
	return view.Id == target || view.Name == target || ok && pane.Handle.Set && pane.Handle.Value == target
}

// ResolveAgentView resolves a target against composed agent views, preferring live matches and
// refusing an ambiguous target.
func ResolveAgentView(views []orchd.AgentView, panes HerePanes, presence map[string]orchd.PresenceEntry, target string) (*orchd.AgentView, error) {
	return oneTarget(views, target,
		func(view orchd.AgentView) bool {
			return AgentTargetMatches(view, panes, target) || shared.AddressOf(view, presence) == target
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
	Ent  *orchd.Entity
	View *orchd.AgentView
}

// DirectEntity finds a direct inventory hit by key, pane id, or name. A live row beats a dead
// one; two live rows is an ambiguity, never a guess.
func directEntity(entities []orchd.Entity, target string) (*orchd.Entity, error) {
	return oneTarget(entities, target,
		func(entity orchd.Entity) bool {
			return entity.Key == target || entity.PaneId != nil && *entity.PaneId == target || entity.Name != nil && *entity.Name == target
		},
		func(entity orchd.Entity) bool {
			return entity.Presence == nil || entity.Presence.Liveness != "dead"
		},
		func(entity orchd.Entity) types.AmbiguousCandidate {
			return types.AmbiguousCandidate{Key: entity.Key, Name: orchd.OfPointer(entity.Name), Detail: orchd.OfPointer(entity.TabLabel)}
		},
	)
}

// CanonicalForStalePane prefers the bridge's canonical presence identity for a pane whose
// registry handle is stale.
func canonicalForStalePane(entities []orchd.Entity, entity orchd.Entity) *orchd.Entity {
	paneID := entity.PaneId
	if shared.IsAgentId(entity.Key) || paneID == nil {
		return nil
	}
	for _, candidate := range entities {
		if shared.IsAgentId(candidate.Key) && candidate.PaneId != nil && *candidate.PaneId == *paneID {
			return &candidate
		}
	}
	return nil
}

func resolveFromInventory(entities []orchd.Entity, views map[string]orchd.AgentView, panes HerePanes, target string) (targetResolution, error) {
	entity, err := directEntity(entities, target)
	if err != nil || entity == nil {
		return targetResolution{}, err
	}
	view := shared.ViewForKey(views, entity.Key)
	canonical := canonicalForStalePane(entities, *entity)
	if canonical == nil {
		return targetResolution{Ent: entity, View: view}, nil
	}
	if view == nil {
		for _, row := range views {
			pane, hasPane := panes[row.Id]
			if hasPane && pane.Handle.Set && entity.PaneId != nil && pane.Handle.Value == *entity.PaneId || row.Name == target {
				copy := row
				view = &copy
				break
			}
		}
	}
	return targetResolution{Ent: canonical, View: view}, nil
}

func resolveFromViews(entities []orchd.Entity, views map[string]orchd.AgentView, panes HerePanes, presence map[string]orchd.PresenceEntry, target string) (targetResolution, error) {
	ordered := make([]orchd.AgentView, 0, len(views))
	for _, view := range views {
		ordered = append(ordered, view)
	}
	found, err := ResolveAgentView(ordered, panes, presence, target)
	if err != nil || found == nil {
		return targetResolution{}, err
	}
	address := shared.AddressOf(*found, presence)
	pane, hasPane := panes[found.Id]
	var handle *string
	if hasPane {
		handle = pane.Handle.Pointer()
	}
	var linked *orchd.Entity
	count := 0
	for _, candidate := range entities {
		matches := candidate.Key == address || handle != nil && candidate.PaneId != nil && *candidate.PaneId == *handle || candidate.Name != nil && *candidate.Name == found.Name
		if matches {
			copy := candidate
			linked = &copy
			count++
		}
	}
	if count != 1 {
		linked = nil
	}
	return targetResolution{Ent: linked, View: found}, nil
}

func entityFromView(view orchd.AgentView, pane *store.AgentPane, presence map[string]orchd.PresenceEntry) orchd.Entity {
	var paneID, backend *string
	if pane != nil {
		paneID = pane.Handle.Pointer()
		backend = pane.Plexer.Pointer()
	}
	var pres *orchd.PresenceEntry
	if entry, ok := presence[view.Id]; ok {
		pres = &entry
	}
	return orchd.Entity{
		Key: shared.AddressOf(view, presence), PaneId: paneID, Managed: true, Name: &view.Name,
		Ended: view.EndedAt != nil, TabLabel: nil, Agent: &view.HarnessId, Focused: false,
		BackendStatus: nil, Backend: backend, Presence: pres, SessionPath: nil, PresenceOnly: true,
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
	if entity.PaneId != nil {
		return *entity.PaneId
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

// LifecycleResolutionFor resolves a lifecycle target from inventory, presence and caller authority.
func LifecycleResolutionFor(ctx context.Context, backends *registry.Registry, db *store.Store, book *presence.Book, settings types.OrchSettings, credential orchd.Caller, target string) (LifecycleResolution, error) {
	allViews, err := presence.SpawnedRecords(ctx, db)
	if err != nil {
		return LifecycleResolution{}, err
	}
	views := make(map[string]orchd.AgentView)
	for key, view := range allViews {
		allowed, err := CallerMayResolveFor(ctx, db, credential, orchd.Entity{Key: key})
		if err != nil {
			return LifecycleResolution{}, err
		}
		if allowed {
			views[key] = view
		}
	}
	loadedEntries, err := book.PresenceList(ctx)
	if err != nil {
		return LifecycleResolution{}, err
	}
	presence := shared.IndexPresenceByID(loadedEntries)
	panes, err := processplace.HerePanes(ctx, db, mapKeys(views))
	if err != nil {
		return LifecycleResolution{}, err
	}
	entities, err := BuildEntities(ctx, db, book, settings, NewCensus(backends), BuildEntitiesOptions{SkipBackends: true})
	if err != nil {
		return LifecycleResolution{}, err
	}
	filtered := make([]orchd.Entity, 0, len(entities))
	for _, entity := range entities {
		allowed, err := CallerMayResolveFor(ctx, db, credential, entity)
		if err != nil {
			return LifecycleResolution{}, err
		}
		if allowed {
			filtered = append(filtered, entity)
		}
	}
	inventory, err := resolveFromInventory(filtered, views, panes, target)
	if err != nil {
		return LifecycleResolution{}, err
	}
	composed := inventory
	if composed.Ent == nil {
		composed, err = resolveFromViews(filtered, views, panes, presence, target)
		if err != nil {
			return LifecycleResolution{}, err
		}
	}
	view := composed.View
	if view == nil && composed.Ent != nil {
		view = shared.ViewForKey(views, composed.Ent.Key)
	}
	var entity *orchd.Entity
	if composed.Ent != nil {
		entity = composed.Ent
	} else if composed.View != nil {
		var pane *store.AgentPane
		if found, ok := panes[composed.View.Id]; ok {
			pane = &found
		}
		built := entityFromView(*composed.View, pane, presence)
		entity = &built
	}
	if entity == nil {
		return LifecycleResolution{}, RefuseForeignTarget(target)
	}
	allowed, err := CallerMayResolveFor(ctx, db, credential, *entity)
	if err != nil {
		return LifecycleResolution{}, err
	}
	if !allowed {
		return LifecycleResolution{}, RefuseForeignTarget(target)
	}
	var pane *store.AgentPane
	if view != nil {
		if found, ok := panes[view.Id]; ok {
			pane = &found
		}
	}
	backendID := paneBackend(pane, entity.Backend)
	return LifecycleResolution{Entity: *entity, Key: entity.Key, View: view, BackendID: orchd.OfPointer(backendID), Handle: lifecycleHandle(*entity, pane)}, nil
}

func mapKeys(views map[string]orchd.AgentView) []string {
	keys := make([]string, 0, len(views))
	for key := range views {
		keys = append(keys, key)
	}
	return keys
}

func paneBackend(pane *store.AgentPane, fallback *string) *string {
	if pane != nil && pane.Plexer.Set {
		return pane.Plexer.Pointer()
	}
	return fallback
}

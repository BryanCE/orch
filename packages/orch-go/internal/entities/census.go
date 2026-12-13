package entities

import (
	"context"
	"fmt"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Census is what each environment answers it still holds, by handle, keyed by backend id.
type Census map[string]map[string]types.BackendTarget[types.BackendHandle]

var (
	heldMutex   sync.Mutex
	held        = map[string]map[string]types.BackendTarget[types.BackendHandle]{}
	watchedMu   sync.Mutex
	watchedByID = map[*store.Store]bool{}
)

func init() {
	store.RegisterMemoReset(clearHeld)
}

// clearHeld drops every environment's held answer, so the next census lists the panes again.
func clearHeld() {
	heldMutex.Lock()
	defer heldMutex.Unlock()
	clear(held)
}

// watchRefreshes has a store's agent refreshes drop the held answers: an agent record that changed
// is a reason to ask again. A store is watched once.
func watchRefreshes(db *store.Store) {
	if db == nil {
		return
	}
	watchedMu.Lock()
	already := watchedByID[db]
	watchedByID[db] = true
	watchedMu.Unlock()
	if !already {
		db.OnAgentRefreshed(func(string) { clearHeld() })
	}
}

// EnabledBackends are the plexers the settings enable; setup and doctor settled whether they exist.
func EnabledBackends(settings types.OrchSettings) []registry.Backend {
	enabled := map[types.BackendId]bool{}
	for _, id := range settings.Enabled.Backends {
		enabled[id] = true
	}
	var backends []registry.Backend
	for _, backend := range registry.AllBackends() {
		if enabled[backend.ID()] {
			backends = append(backends, backend)
		}
	}
	return backends
}

// listPanes asks a backend for its panes, and reports false when the backend has no placement inventory.
func listPanes(ctx context.Context, backend registry.Backend) (map[string]types.BackendTarget[types.BackendHandle], bool, error) {
	targets, has, err := backend.Inventory(ctx)
	if !has {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("%s did not list its panes: %s. Run: orch doctor", backend.ID(), util.ErrorMessage(err))
	}
	panes := make(map[string]types.BackendTarget[types.BackendHandle], len(targets))
	for _, target := range targets {
		panes[handleString(target.Handle)] = target
	}
	return panes, true, nil
}

// plexersInUse are the enabled plexers orch has a reason to ask: the default, and each one a live agent sits in.
func plexersInUse(settings types.OrchSettings, views map[string]orchd.AgentView) []registry.Backend {
	used := map[string]bool{}
	if settings.Defaults.Backend != nil {
		used[string(*settings.Defaults.Backend)] = true
	}
	for _, view := range views {
		if view.EndedAt == nil && view.Environment.Plexer != nil {
			used[*view.Environment.Plexer] = true
		}
	}
	var inUse []registry.Backend
	for _, backend := range EnabledBackends(settings) {
		if used[string(backend.ID())] {
			inUse = append(inUse, backend)
		}
	}
	return inUse
}

func heldFor(id string) (map[string]types.BackendTarget[types.BackendHandle], bool) {
	heldMutex.Lock()
	defer heldMutex.Unlock()
	panes, found := held[id]
	return panes, found
}

func hold(id string, panes map[string]types.BackendTarget[types.BackendHandle]) {
	heldMutex.Lock()
	defer heldMutex.Unlock()
	held[id] = panes
}

// HeldCensus is the census as orch holds it: listed once per plexer in use, trusted until an agent record changes.
// The store is the one whose agent refreshes end that trust; nil watches none.
func HeldCensus(ctx context.Context, db *store.Store, settings types.OrchSettings, views map[string]orchd.AgentView) (Census, error) {
	watchRefreshes(db)
	census := Census{}
	for _, backend := range plexersInUse(settings, views) {
		id := string(backend.ID())
		current, found := heldFor(id)
		if !found {
			listed, has, err := listPanes(ctx, backend)
			if err != nil {
				return nil, err
			}
			if !has {
				continue
			}
			current = listed
		}
		hold(id, current)
		census[id] = current
	}
	return census, nil
}

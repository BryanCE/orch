package entities

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CensusSnapshot is what each environment answers it still holds, by handle, keyed by backend id.
type CensusSnapshot map[string]map[string]types.BackendTarget[types.BackendHandle]

// Census owns the held backend answers for one daemon, asked of the backends it composed.
type Census struct {
	backends    *registry.Registry
	mu          sync.Mutex
	held        CensusSnapshot
	watchedByID map[*store.Store]bool
}

// NewCensus builds a daemon's held-backend census over its backends.
func NewCensus(backends *registry.Registry) *Census {
	return &Census{backends: backends, held: make(CensusSnapshot), watchedByID: make(map[*store.Store]bool)}
}

// clearHeld drops every environment's held answer, so the next census lists the panes again.
func (c *Census) clearHeld() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.held)
}

// watchRefreshes has a store's agent refreshes drop the held answers: an agent record that changed
// is a reason to ask again. A store is watched once.
func (c *Census) watchRefreshes(db *store.Store) {
	if db == nil {
		return
	}
	c.mu.Lock()
	already := c.watchedByID[db]
	c.watchedByID[db] = true
	c.mu.Unlock()
	if !already {
		db.OnAgentRefreshed(func(string) { c.clearHeld() })
	}
}

// EnabledBackends are the plexers the settings enable; setup and doctor settled whether they exist.
func (c *Census) EnabledBackends(settings types.OrchSettings) []registry.Backend {
	var backends []registry.Backend
	for _, backend := range c.backends.AllBackends() {
		if slices.Contains(settings.Enabled.Backends, backend.ID()) {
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
func (c *Census) plexersInUse(settings types.OrchSettings, views map[string]orchd.AgentView) []registry.Backend {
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
	for _, backend := range c.EnabledBackends(settings) {
		if used[string(backend.ID())] {
			inUse = append(inUse, backend)
		}
	}
	return inUse
}

func (c *Census) heldFor(id string) (map[string]types.BackendTarget[types.BackendHandle], bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	panes, found := c.held[id]
	return panes, found
}

func (c *Census) hold(id string, panes map[string]types.BackendTarget[types.BackendHandle]) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.held[id] = panes
}

// HeldCensus is the census as orch holds it: listed once per plexer in use, trusted until an agent record changes.
// The store is the one whose agent refreshes end that trust; nil watches none.
func (c *Census) HeldCensus(ctx context.Context, db *store.Store, settings types.OrchSettings, views map[string]orchd.AgentView) (CensusSnapshot, error) {
	c.watchRefreshes(db)
	census := CensusSnapshot{}
	for _, backend := range c.plexersInUse(settings, views) {
		id := string(backend.ID())
		current, found := c.heldFor(id)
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
		c.hold(id, current)
		census[id] = current
	}
	return census, nil
}

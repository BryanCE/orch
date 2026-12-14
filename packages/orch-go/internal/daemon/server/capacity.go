package server

import (
	"context"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type capacityEntry struct {
	settings *types.OrchSettings
	capacity policy.HeldCapacity
}

// capacityCache holds a fleet's capacity until an agent changes or its settings reload.
type capacityCache struct {
	mu      sync.Mutex
	orchDir types.OrchDir
	db      *store.Store
	book    *presence.Book
	held    *capacityEntry
}

// NewCapacityCache creates a capacity cache invalidated whenever the store refreshes an agent.
func NewCapacityCache(orchDir types.OrchDir, db *store.Store, book *presence.Book) *capacityCache {
	cache := &capacityCache{orchDir: orchDir, db: db, book: book}
	db.OnAgentRefreshed(func(agentID string) { cache.ForgetCapacity(orchDir) })
	return cache
}

// HeldCapacity returns the fleet's capacity as orchd holds it, recomputing after an agent changes or settings reload.
func (cache *capacityCache) HeldCapacity(ctx context.Context, settings *types.OrchSettings) (policy.HeldCapacity, error) {
	cache.mu.Lock()
	if current := cache.held; current != nil && current.settings == settings {
		cache.mu.Unlock()
		return current.capacity, nil
	}
	cache.mu.Unlock()

	views, err := cache.db.AgentViewIndex(ctx)
	if err != nil {
		return policy.HeldCapacity{}, err
	}
	entries, err := cache.book.LoadPresence(ctx, cache.db)
	if err != nil {
		return policy.HeldCapacity{}, err
	}
	presenceByID := make(map[string]*orchd.PresenceEntry, len(entries))
	for id, entry := range entries {
		presenceByID[id] = &entry
	}
	host, err := hosts.HostIdentity()
	if err != nil {
		return policy.HeldCapacity{}, err
	}
	capacity := policy.FleetCapacityOf(views, presenceByID, policy.CapacitySettings{
		Fleet: struct {
			MaxAgentsPerPack  float64            `json:"max_agents_per_pack"`
			MaxAgentsPerSpace map[string]float64 `json:"max_agents_per_space"`
			MaxAgentsTotal    *float64           `json:"max_agents_total"`
		}{
			MaxAgentsPerPack:  float64(settings.Fleet.MaxAgentsPerPack),
			MaxAgentsPerSpace: int64MapToFloat(settings.Fleet.MaxAgentsPerSpace),
			MaxAgentsTotal:    int64PointerToFloat(settings.Fleet.MaxAgentsTotal),
		},
		Spaces: settings.Spaces,
	}, host)

	cache.mu.Lock()
	cache.held = &capacityEntry{settings: settings, capacity: capacity}
	cache.mu.Unlock()
	return capacity, nil
}

// ForgetCapacity removes the cached capacity for one orch directory.
func (cache *capacityCache) ForgetCapacity(orchDir types.OrchDir) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.orchDir == orchDir {
		cache.held = nil
	}
}

func int64MapToFloat(values map[string]int64) map[string]float64 {
	converted := make(map[string]float64, len(values))
	for key, value := range values {
		converted[key] = float64(value)
	}
	return converted
}

func int64PointerToFloat(value *int64) *float64 {
	if value == nil {
		return nil
	}
	converted := float64(*value)
	return &converted
}

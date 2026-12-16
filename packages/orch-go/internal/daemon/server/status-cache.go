package server

import (
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// StatusCache retains the last environment reported by each linked host.
type StatusCache struct {
	mu          sync.Mutex
	lastBackend map[string]*string
}

// NewStatusCache creates the linked-host status cache for one daemon.
func NewStatusCache() *StatusCache {
	return &StatusCache{lastBackend: make(map[string]*string)}
}

// Remember records the environments in a batch of linked-host rows.
func (c *StatusCache) Remember(rows []orchd.StatusRow) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, row := range rows {
		c.lastBackend[row.Key] = row.Backend.Pointer()
	}
}

// Backend returns the last environment a linked host reported for key.
func (c *StatusCache) Backend(key string) (orchd.Optional[string], bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	backend, ok := c.lastBackend[key]
	return orchd.OfPointer(backend), ok
}

package store

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Handle is the store connection orchd holds for its whole life. The TypeScript side finds its one
// cached connection by orch dir; the Go side passes this handle to whoever needs the store.
//
// A reset or a rebuild replaces the file under orchd. Reopen follows the new file: every Get after
// it returns the new connection, and a call already running on the old one finishes there.
type Handle struct {
	orchDir     string
	busyTimeout time.Duration
	current     atomic.Pointer[Store]
	openedMu    sync.RWMutex
	opened      os.FileInfo
	// reopening keeps two Reopen calls from opening the file at once.
	reopening sync.Mutex
}

// OpenHandle opens the store of an orch dir, as Open does, and returns the handle that holds it.
func OpenHandle(ctx context.Context, orchDir string, busyTimeout time.Duration) (*Handle, error) {
	opened, err := Open(ctx, orchDir, busyTimeout)
	if err != nil {
		return nil, err
	}
	handle := &Handle{orchDir: orchDir, busyTimeout: busyTimeout}
	handle.current.Store(opened)
	handle.opened, _ = os.Stat(DatabasePath(types.OrchDir(orchDir)))
	return handle, nil
}

// Get is the open store.
func (h *Handle) Get() *Store { return h.current.Load() }

// StoreReplaced reports whether the store file this handle opened is gone or replaced.
func (h *Handle) StoreReplaced() bool {
	h.openedMu.RLock()
	held := h.opened
	h.openedMu.RUnlock()
	if held == nil {
		return false
	}
	current, err := os.Stat(DatabasePath(types.OrchDir(h.orchDir)))
	return err != nil || !os.SameFile(held, current)
}

// Reopen opens the store file that is at the orch dir now and closes the connection to the one it
// replaced. When
// the new file does not open, the handle keeps the old connection and returns the error.
func (h *Handle) Reopen(ctx context.Context) error {
	h.reopening.Lock()
	defer h.reopening.Unlock()
	opened, err := Open(ctx, h.orchDir, h.busyTimeout)
	if err != nil {
		return err
	}
	replaced := h.current.Swap(opened)
	h.openedMu.Lock()
	h.opened, _ = os.Stat(DatabasePath(types.OrchDir(h.orchDir)))
	h.openedMu.Unlock()
	return replaced.Close()
}

// Close closes the open store.
func (h *Handle) Close() error { return h.current.Load().Close() }

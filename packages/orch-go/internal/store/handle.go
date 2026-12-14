package store

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Handle is the store connection orchd holds for its whole life. The TypeScript side finds its one
// cached connection by orch dir; the Go side passes this handle to whoever needs the store.
//
// A reset or a rebuild replaces the file under orchd. Reopen follows the new file: every Get after
// it returns the new connection, and a call already running on the old one finishes there.
type openedStore struct {
	store *Store
	file  os.FileInfo
}

type Handle struct {
	orchDir     string
	busyTimeout time.Duration
	current     atomic.Pointer[openedStore]
	probe       processidentity.InstanceProbe
	// reopening keeps two Reopen calls from opening the file at once.
	reopening sync.Mutex
}

func openStore(ctx context.Context, orchDir string, busyTimeout time.Duration, probe processidentity.InstanceProbe) (*openedStore, error) {
	opened, err := Open(ctx, orchDir, busyTimeout)
	if err != nil {
		return nil, err
	}
	file, err := os.Stat(DatabasePath(types.OrchDir(orchDir)))
	if err != nil {
		_ = opened.Close()
		return nil, err
	}
	opened.probe = probe
	return &openedStore{store: opened, file: file}, nil
}

// OpenHandle opens the store of an orch dir, as Open does, and returns the handle that holds it.
func OpenHandle(ctx context.Context, orchDir string, busyTimeout time.Duration, probe processidentity.InstanceProbe) (*Handle, error) {
	opened, err := openStore(ctx, orchDir, busyTimeout, probe)
	if err != nil {
		return nil, err
	}
	handle := &Handle{orchDir: orchDir, busyTimeout: busyTimeout, probe: probe}
	handle.current.Store(opened)
	return handle, nil
}

// Get is the open store.
func (h *Handle) Get() *Store { return h.current.Load().store }

// StoreReplaced reports whether the store file this handle opened is gone or replaced.
func (h *Handle) StoreReplaced() bool {
	current, err := os.Stat(DatabasePath(types.OrchDir(h.orchDir)))
	return err != nil || !os.SameFile(h.current.Load().file, current)
}

// Reopen opens the store file that is at the orch dir now and closes the connection to the one it
// replaced. When
// the new file does not open, the handle keeps the old connection and returns the error.
func (h *Handle) Reopen(ctx context.Context) error {
	h.reopening.Lock()
	defer h.reopening.Unlock()
	opened, err := openStore(ctx, h.orchDir, h.busyTimeout, h.probe)
	if err != nil {
		return err
	}
	replaced := h.current.Swap(opened)
	return replaced.store.Close()
}

// Close closes the open store.
func (h *Handle) Close() error { return h.current.Load().store.Close() }

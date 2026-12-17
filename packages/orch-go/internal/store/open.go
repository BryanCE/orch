// Package store reads the orch store, $ORCH_DIR/orch.db: the SQLite file the TypeScript orchd and
// the Go orchd share. One orchd holds an orch dir at a time, so a reader here shares the file
// with at most one writer.
package store

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// Store is an open orch store. Its methods are safe to call from many goroutines at once.
type Store struct {
	db            *connection
	writable      bool
	writes        writeQueue
	identityMu    sync.Mutex
	identity      string
	fleet         fleetCache
	eventMu       sync.Mutex
	eventSeq      int64
	eventSeqValid bool
	runMu         sync.Mutex
	busyTimeout   time.Duration
	unitMu        sync.Mutex
	unitEnd       chan struct{}
	runListeners  []func(*Store, orchd.RunRecord)
	closeOnce     sync.Once
	closeErr      error
	now           func() time.Time
}

// openReadOnly opens the store file at path for reading. It never creates or changes the file.
func openReadOnly(ctx context.Context, path string) (*Store, error) {
	extra := url.Values{}
	extra.Set("mode", "ro")
	db, err := openSQLite(ctx, path, 0, extra)
	if err != nil {
		return nil, err
	}
	s := newStore(db, false, 0, nil)
	return s, nil
}

// Close lands the queued writes and releases the store's connections. Every call after the first
// returns the first call's result. A store opened for writing leaves WAL mode first: a WAL file can
// stay locked past close on Windows, and leaving WAL lets the store file be removed the moment Close
// returns.
func (s *Store) Close(ctx context.Context) error {
	s.closeOnce.Do(func() { s.closeErr = s.release(ctx) })
	return s.closeErr
}

// release lands the queued writes and closes the connections, once.
func (s *Store) release(ctx context.Context) error {
	s.stopDrainLoop()
	s.DrainWrites(ctx)
	if s.writable {
		// Two statements: a checkpoint that fails must not skip the journal mode reset. Another
		// connection can hold the file, so a failure here is reported and Close goes on.
		report := s.failureReport()
		if _, err := s.db.raw.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
			report(fmt.Errorf("store close: checkpoint: %w", err))
		}
		if _, err := s.db.raw.Exec("PRAGMA journal_mode = DELETE"); err != nil {
			report(fmt.Errorf("store close: journal mode: %w", err))
		}
	}
	return s.db.raw.Close()
}

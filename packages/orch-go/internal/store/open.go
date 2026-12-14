// Package store reads the orch store, $ORCH_DIR/orch.db: the SQLite file the TypeScript orchd and
// the Go orchd share. One orchd holds an orch dir at a time, so a reader here shares the file
// with at most one writer.
package store

import (
	"context"
	"net/url"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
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
	probe         processidentity.InstanceProbe
}

// openReadOnly opens the store file at path for reading. It never creates or changes the file.
// busyTimeout is how long a read waits on the writer's lock before it fails.
func openReadOnly(ctx context.Context, path string, busyTimeout time.Duration) (*Store, error) {
	extra := url.Values{}
	extra.Set("mode", "ro")
	db, err := openSQLite(ctx, path, busyTimeout, extra)
	if err != nil {
		return nil, err
	}
	s := newStore(db, false, busyTimeout)
	return s, nil
}

// Close lands the queued writes and releases the store's connections. A store opened for writing
// leaves WAL mode first: a WAL file can stay locked past close on Windows, and leaving WAL lets
// the store file be removed the moment Close returns.
// ProcessProbe is the process identity probe this store handle was opened with.
func (s *Store) ProcessProbe() processidentity.InstanceProbe { return s.probe }

func (s *Store) Close() error {
	s.stopDrainLoop()
	s.DrainWrites(context.Background())
	if s.writable {
		// Two statements: a checkpoint that fails must not skip the journal mode reset.
		_, _ = s.db.raw.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
		_, _ = s.db.raw.Exec("PRAGMA journal_mode = DELETE")
	}
	return s.db.raw.Close()
}

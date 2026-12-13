// Package store reads the orch store, $ORCH_DIR/orch.db: the SQLite file the TypeScript orchd and
// the Go orchd share. One orchd holds an orch dir at a time, so a reader here shares the file
// with at most one writer.
package store

import (
	"context"
	"database/sql"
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
	runListeners  []func(*Store, orchd.RunRecord)
}

// OpenReadOnly opens the store file at path for reading. It never creates or changes the file.
// busyTimeout is how long a read waits on the writer's lock before it fails.
func OpenReadOnly(ctx context.Context, path string, busyTimeout time.Duration) (*Store, error) {
	u := url.URL{Scheme: "file", Path: path}
	query := url.Values{}
	query.Set("mode", "ro")
	query.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()))
	query.Add("_pragma", "foreign_keys(1)")
	u.RawQuery = query.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	return newStore(db, false), nil
}

// Close lands the queued writes and releases the store's connections. A store opened for writing
// leaves WAL mode first: a WAL file can stay locked past close on Windows, and leaving WAL lets
// the store file be removed the moment Close returns.
func (s *Store) Close() error {
	s.stopDrainLoop()
	s.DrainWrites(context.Background())
	if s.writable {
		// Two statements: a checkpoint that fails must not skip the journal mode reset.
		_, _ = s.db.raw.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
		_, _ = s.db.raw.Exec("PRAGMA journal_mode = DELETE")
	}
	err := s.db.raw.Close()
	resetMemos()
	return err
}

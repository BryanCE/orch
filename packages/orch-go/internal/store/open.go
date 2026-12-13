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
	db            *sql.DB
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
	return &Store{db: db}, nil
}

// Close releases the store's connections.
func (s *Store) Close() error {
	return s.db.Close()
}

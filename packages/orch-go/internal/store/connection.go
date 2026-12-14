package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var (
	openedFilesMu sync.Mutex
	// openedFiles is the file each orch dir's store was opened on, to spot a store replaced under it.
	openedFiles  = map[types.OrchDir]os.FileInfo{}
	openStoresMu sync.Mutex
	// openStores is every store opened for writing that is not closed yet: the memo CloseAllStores clears.
	openStores   = map[*Store]struct{}{}
	memoResetsMu sync.Mutex
	memoResets   []func()
)

// recordOpenedFile remembers the file the store of orchDir was just opened on, and returns that
// file's identity. It returns nil when the file cannot be stat'ed, and then nothing is remembered.
func recordOpenedFile(orchDir types.OrchDir, path string) os.FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	openedFilesMu.Lock()
	defer openedFilesMu.Unlock()
	openedFiles[orchDir] = info
	return info
}

// registerOpenStore adds a store opened for writing to the memo.
func registerOpenStore(s *Store) {
	openStoresMu.Lock()
	defer openStoresMu.Unlock()
	openStores[s] = struct{}{}
}

// forgetStore removes one closed store's entries: its place in the memo, and the file identity it
// was opened on, unless a later open of the same orch dir has recorded a newer file since.
func forgetStore(s *Store) {
	openStoresMu.Lock()
	delete(openStores, s)
	openStoresMu.Unlock()
	openedFilesMu.Lock()
	defer openedFilesMu.Unlock()
	if held, ok := openedFiles[s.orchDir]; ok && held == s.opened {
		delete(openedFiles, s.orchDir)
	}
}

// CloseAllStores closes every store opened for writing and clears the memo: the file identities
// they were opened on and every registered memo reset. It closes every store even when one fails,
// and returns the first error.
func CloseAllStores() error {
	openStoresMu.Lock()
	stores := make([]*Store, 0, len(openStores))
	for s := range openStores {
		stores = append(stores, s)
	}
	openStoresMu.Unlock()
	var first error
	for _, s := range stores {
		if err := s.Close(); err != nil && first == nil {
			first = err
		}
	}
	resetMemos()
	return first
}

// StoreReplaced reports whether the store file this process holds open is gone or replaced, as a reset
// or a rebuild leaves it. An orch dir this process never opened is not replaced.
func StoreReplaced(orchDir types.OrchDir) bool {
	openedFilesMu.Lock()
	held, ok := openedFiles[orchDir]
	openedFilesMu.Unlock()
	if !ok {
		return false
	}
	current, err := os.Stat(DatabasePath(orchDir))
	return err != nil || !os.SameFile(held, current)
}

// RegisterMemoReset registers a function that runs each time the memo caches are cleared, which is when a
// store closes.
func RegisterMemoReset(reset func()) {
	memoResetsMu.Lock()
	defer memoResetsMu.Unlock()
	memoResets = append(memoResets, reset)
}

// resetMemos runs every registered memo reset.
func resetMemos() {
	memoResetsMu.Lock()
	resets := append([]func(){}, memoResets...)
	memoResetsMu.Unlock()
	for _, reset := range resets {
		reset()
	}
}

// DatabasePath returns the path to the store database in an orch dir.
func DatabasePath(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), orchd.StoreFilesDatabase)
}

// StoreExists reports whether an orch dir has an open store or a database file.
func StoreExists(orchDir types.OrchDir) bool {
	openStoresMu.Lock()
	for store := range openStores {
		if store.orchDir == orchDir {
			openStoresMu.Unlock()
			return true
		}
	}
	openStoresMu.Unlock()
	_, err := os.Stat(DatabasePath(orchDir))
	return err == nil
}

// StoreFiles returns the store and its WAL and shared-memory siblings.
func StoreFiles(orchDir types.OrchDir) []string {
	file := DatabasePath(orchDir)
	return []string{file, file + "-wal", file + "-shm"}
}

// StoreRebuildRemedy describes how to rebuild the store by hand.
func StoreRebuildRemedy(orchDir types.OrchDir) string {
	files := StoreFiles(orchDir)
	return "Rebuild it: run 'orch daemon stop', move " + strings.Join(files, ", ") + " aside, then run 'orch daemon start'. orch recreates the store at the current migration."
}

// AssertStoreRecreatable refuses destructive store maintenance that the caller may not perform.
func AssertStoreRecreatable(orchDir types.OrchDir) error {
	credential, err := launch.LaunchCredentialValue(os.Getenv)
	if err != nil {
		return err
	}
	file := DatabasePath(orchDir)
	if credential != nil {
		return fmt.Errorf("orch: a spawned agent never rebuilds %s. Report the skew to the user or the pack's orch, who rebuilds it, and change nothing.", file)
	}
	workers := LivePresenceHolders(orchDir).Workers
	if len(workers) > 0 {
		noun := "s are"
		if len(workers) == 1 {
			noun = " is"
		}
		return fmt.Errorf("orch: refusing to rebuild %s while %d worker%s live: %s. Their identity exists only in this store; close them first ('orch close --all'), then retry.", file, len(workers), noun, strings.Join(workers, ", "))
	}
	return nil
}

// Open opens the store of an orch dir for reading and writing, applying every migration first.
func Open(ctx context.Context, orchDir string, busyTimeout time.Duration) (*Store, error) {
	path := filepath.Join(orchDir, orchd.StoreFilesDatabase)
	extra := url.Values{}
	// Every transaction takes the write lock when it begins, as the TypeScript BEGIN IMMEDIATE does.
	extra.Set("_txlock", "immediate")
	db, err := openSQLite(ctx, path, busyTimeout, extra)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := rejectPredatingMigrations(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := migrate(ctx, db, Migrations); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate store %s: %w", path, err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode = WAL"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set store journal mode: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA synchronous = NORMAL"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set store synchronous mode: %w", err)
	}
	s := newStore(db, true)
	s.orchDir = types.OrchDir(orchDir)
	s.opened = recordOpenedFile(s.orchDir, path)
	registerOpenStore(s)
	return s, nil
}

func openSQLite(ctx context.Context, path string, busyTimeout time.Duration, extra url.Values) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path}
	query := url.Values{}
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()))
	for key, values := range extra {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	u.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	return db, nil
}

func rejectPredatingMigrations(ctx context.Context, db *sql.DB) error {
	_, found, err := queryRow(ctx, db, "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' LIMIT 1", nil, scanValue[string])
	if err != nil || !found {
		return err
	}
	_, found, err = queryRow(ctx, db, "SELECT name FROM sqlite_master WHERE type = 'table' AND name = '__drizzle_migrations'", nil, scanValue[string])
	if !found && err == nil {
		return fmt.Errorf("store has tables but no record of the migrations that create them")
	}
	return err
}

func migrate(ctx context.Context, db *sql.DB, migrations []Migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS \"__drizzle_migrations\" (\n\t\t\t\tid INTEGER PRIMARY KEY,\n\t\t\t\thash text NOT NULL,\n\t\t\t\tcreated_at numeric,\n\t\t\t\tname text,\n\t\t\t\tapplied_at TEXT\n\t\t\t)"); err != nil {
		return err
	}
	names, err := queryRows(ctx, tx, "SELECT name FROM `__drizzle_migrations`", nil, func(scan func(dest ...any) error) (sql.NullString, error) {
		var name sql.NullString
		err := scan(&name)
		return name, err
	})
	if err != nil {
		return err
	}
	applied := make(map[string]struct{})
	for _, name := range names {
		if name.Valid {
			applied[name.String] = struct{}{}
		}
	}
	for _, migration := range migrations {
		if _, exists := applied[migration.Name]; exists {
			continue
		}
		for _, statement := range migration.Statements {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("migration %s: %w", migration.Name, err)
			}
		}
		appliedAt := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		if _, err := tx.ExecContext(ctx, "INSERT INTO `__drizzle_migrations` (hash, created_at, name, applied_at) VALUES (?, ?, ?, ?)", migration.Hash, migration.FolderMillis, migration.Name, appliedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LiveHolders splits live store processes by the cost of losing their rows.
type LiveHolders struct {
	Workers    []string `json:"workers"`
	Registered []string `json:"registered"`
}

// LivePresenceHolders reads the process rows from the store, treating remote and unprovable processes as live.
func LivePresenceHolders(orchDir types.OrchDir) LiveHolders {
	result := LiveHolders{Workers: []string{}, Registered: []string{}}
	path := filepath.Join(string(orchDir), orchd.StoreFilesDatabase)
	db, err := sql.Open("sqlite", readOnlyStoreURL(path))
	if err != nil {
		return result
	}
	defer db.Close()
	type presenceRow struct {
		AgentID    string
		HostID     string
		Pid        int64
		StartToken sql.NullString
		Kind       string
	}
	rows, err := queryRows(context.Background(), db, "SELECT p.agent_id, h.host_id, p.pid, p.start_token, a.kind FROM agent_processes p JOIN agents a ON a.id = p.agent_id JOIN agent_hosts h ON h.agent_id = p.agent_id AND h.until IS NULL WHERE p.until IS NULL", nil, func(scan func(dest ...any) error) (presenceRow, error) {
		var row presenceRow
		err := scan(&row.AgentID, &row.HostID, &row.Pid, &row.StartToken, &row.Kind)
		return row, err
	})
	if err != nil {
		return LiveHolders{Workers: []string{}, Registered: []string{}}
	}
	for _, row := range rows {
		local, err := localprocess.LocalProcessOf(orchd.HostedProcess{Host: orchd.HostId(row.HostID), Pid: row.Pid, StartToken: connectionNullableString(row.StartToken)})
		if err == nil && local != nil {
			if !processidentity.RecordedInstanceIsLive(types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: local.Pid, StartToken: local.StartToken}, Brand: "LocalProcess"}, processidentity.OSProbe) {
				continue
			}
		}
		if row.Kind == "agent" {
			result.Workers = append(result.Workers, row.AgentID)
		} else {
			result.Registered = append(result.Registered, row.AgentID)
		}
	}
	return result
}

func connectionNullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func readOnlyStoreURL(path string) string {
	u := url.URL{Scheme: "file", Path: path}
	query := url.Values{}
	query.Set("mode", "ro")
	u.RawQuery = query.Encode()
	return u.String()
}

// WithTransaction runs run in one transaction. It commits when run returns nil and rolls back otherwise, so a
// writer composed of writers runs its parts in one run and they commit or roll back together.
func (s *Store) WithTransaction(ctx context.Context, run func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if err := run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

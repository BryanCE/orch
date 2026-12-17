package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DatabasePath returns the path to the store database in an orch dir.
func DatabasePath(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), orchd.StoreFilesDatabase)
}

// storeExists reports whether an orch dir has a database file.
func storeExists(orchDir types.OrchDir) bool {
	_, err := os.Stat(DatabasePath(orchDir))
	return err == nil
}

func openReadOnlyStore(file string) (*sql.DB, error) {
	address, err := storeAddress(file, readOnly)
	if err != nil {
		return nil, err
	}
	return sql.Open("sqlite", address)
}

// storeFiles returns the store and its WAL and shared-memory siblings.
func storeFiles(orchDir types.OrchDir) []string {
	file := DatabasePath(orchDir)
	return []string{file, file + "-wal", file + "-shm"}
}

// StoreRebuildRemedy describes how to rebuild the store by hand.
func StoreRebuildRemedy(orchDir types.OrchDir) string {
	files := storeFiles(orchDir)
	return "Rebuild it: run 'orch daemon stop', move " + strings.Join(files, ", ") + " aside, then run 'orch daemon start'. orch recreates the store at the current migration."
}

// assertStoreRecreatable refuses destructive store maintenance that the caller may not perform.
func assertStoreRecreatable(ctx context.Context, thisHost hosts.Here, orchDir types.OrchDir, probe processidentity.InstanceProbe) error {
	credential, err := launch.LaunchCredentialValue(os.Getenv)
	if err != nil {
		return err
	}
	file := DatabasePath(orchDir)
	if credential.Set {
		return fmt.Errorf("orch: a spawned agent never rebuilds %s. Report the skew to the user or the pack's orch, who rebuilds it, and change nothing.", file)
	}
	live, err := LivePresenceHolders(ctx, thisHost, orchDir, probe)
	if err != nil {
		return err
	}
	workers := live.Workers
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
func Open(ctx context.Context, orchDir string, busyTimeout time.Duration, now func() time.Time) (*Store, error) {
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
		return nil, errors.Join(fmt.Errorf("open store %s: %w", path, err), db.Close())
	}
	if err := migrate(ctx, db, Migrations, now); err != nil {
		return nil, errors.Join(fmt.Errorf("migrate store %s: %w", path, err), db.Close())
	}
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode = WAL"); err != nil {
		return nil, errors.Join(fmt.Errorf("set store journal mode: %w", err), db.Close())
	}
	if _, err := db.ExecContext(ctx, "PRAGMA synchronous = NORMAL"); err != nil {
		return nil, errors.Join(fmt.Errorf("set store synchronous mode: %w", err), db.Close())
	}
	s := newStore(db, true, busyTimeout, now)
	return s, nil
}

// storeAddress is the address SQLite opens the database file at path by, with query. The path part is
// absolute and starts with a slash on every system: a Windows path with a drive reads `file:///C:/…`,
// where a path with no leading slash would read the drive as a host name.
func storeAddress(path string, query url.Values) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("store path %s: %w", path, err)
	}
	slashed := filepath.ToSlash(absolute)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	address := url.URL{Scheme: "file", Path: slashed, RawQuery: query.Encode()}
	return address.String(), nil
}

func openSQLite(ctx context.Context, path string, busyTimeout time.Duration, extra url.Values) (*sql.DB, error) {
	query := url.Values{}
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()))
	for key, values := range extra {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	address, err := storeAddress(path, query)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", address)
	if err != nil {
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("open store %s: %w", path, err), db.Close())
	}
	return db, nil
}

func rejectPredatingMigrations(ctx context.Context, db *sql.DB) error {
	_, found, err := queryRow(ctx, direct{db}, stmt("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' LIMIT 1"), scanValue[string])
	if err != nil || !found {
		return err
	}
	_, found, err = queryRow(ctx, direct{db}, stmt("SELECT name FROM sqlite_master WHERE type = 'table' AND name = '__drizzle_migrations'"), scanValue[string])
	if !found && err == nil {
		return fmt.Errorf("store has tables but no record of the migrations that create them")
	}
	return err
}

func migrate(ctx context.Context, db *sql.DB, migrations []Migration, now func() time.Time) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS \"__drizzle_migrations\" (\n\t\t\t\tid INTEGER PRIMARY KEY,\n\t\t\t\thash text NOT NULL,\n\t\t\t\tcreated_at numeric,\n\t\t\t\tname text,\n\t\t\t\tapplied_at TEXT\n\t\t\t)"); err != nil {
		return err
	}
	names, err := queryRows(ctx, direct{tx}, stmt("SELECT name FROM `__drizzle_migrations`"), func(scan scanRow) (sql.NullString, error) {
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
		appliedAt := now().UTC().Format("2006-01-02T15:04:05.000Z")
		if _, err := tx.ExecContext(ctx, "INSERT INTO `__drizzle_migrations` (hash, created_at, name, applied_at) VALUES (?, ?, ?, ?)", migration.Hash, migration.FolderMillis, migration.Name, appliedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// liveHolders splits live store processes by the cost of losing their rows.
type liveHolders struct {
	Workers    []string `json:"workers"`
	Registered []string `json:"registered"`
}

// LivePresenceHolders reads the process rows from the store, treating remote and unprovable processes as live.
func LivePresenceHolders(ctx context.Context, thisHost hosts.Here, orchDir types.OrchDir, probe processidentity.InstanceProbe) (holders liveHolders, err error) {
	result := liveHolders{Workers: []string{}, Registered: []string{}}
	path := filepath.Join(string(orchDir), orchd.StoreFilesDatabase)
	db, err := openReadOnlyStore(path)
	if err != nil {
		return result, err
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			err = fmt.Errorf("close live presence store: %w", closeErr)
		}
	}()
	type presenceRow struct {
		AgentID    types.AgentId
		HostID     orchd.HostId
		Pid        int64
		StartToken sql.NullString
		Kind       string
	}
	rows, err := queryRows(ctx, direct{db}, stmt("SELECT p.agent_id, h.host_id, p.pid, p.start_token, a.kind FROM agent_processes p JOIN agents a ON a.id = p.agent_id JOIN agent_hosts h ON h.agent_id = p.agent_id AND h.until IS NULL WHERE p.until IS NULL"), func(scan scanRow) (presenceRow, error) {
		var row presenceRow
		err := scan(&row.AgentID, &row.HostID, &row.Pid, &row.StartToken, &row.Kind)
		return row, err
	})
	if err != nil {
		return liveHolders{Workers: []string{}, Registered: []string{}}, nil
	}
	for _, row := range rows {
		local, err := processidentity.LocalProcessOf(thisHost, orchd.HostedProcess{Host: orchd.HostId(row.HostID), Pid: row.Pid, StartToken: connectionNullableString(row.StartToken)})
		if err == nil && local != nil {
			if !processidentity.RecordedInstanceIsLive(ctx, types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: local.Pid, StartToken: local.StartToken}}, probe) {
				continue
			}
		}
		if row.Kind == "agent" {
			result.Workers = append(result.Workers, string(row.AgentID))
		} else {
			result.Registered = append(result.Registered, string(row.AgentID))
		}
	}
	return result, nil
}

func connectionNullableString(value sql.NullString) orchd.Optional[string] {
	if !value.Valid {
		return orchd.Optional[string]{}
	}
	return orchd.Some(value.String)
}

// readOnly is the query that opens a database file for reading only.
var readOnly = url.Values{"mode": {"ro"}}

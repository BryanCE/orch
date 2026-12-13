package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// Open opens the store of an orch dir for reading and writing, applying every migration first.
func Open(ctx context.Context, orchDir string, busyTimeout time.Duration) (*Store, error) {
	path := filepath.Join(orchDir, orchd.StoreFilesDatabase)
	u := url.URL{Scheme: "file", Path: path}
	query := url.Values{}
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()))
	u.RawQuery = query.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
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
	return &Store{db: db}, nil
}

func rejectPredatingMigrations(ctx context.Context, db *sql.DB) error {
	var tableName string
	err := db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' LIMIT 1").Scan(&tableName)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	err = db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name = '__drizzle_migrations'").Scan(&tableName)
	if err == sql.ErrNoRows {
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
	if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS `__drizzle_migrations` (\n  id INTEGER PRIMARY KEY,\n  hash text NOT NULL,\n  created_at numeric,\n  name text,\n  applied_at TEXT\n)"); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT name FROM `__drizzle_migrations`")
	if err != nil {
		return err
	}
	applied := make(map[string]struct{})
	for rows.Next() {
		var name sql.NullString
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return err
		}
		if name.Valid {
			applied[name.String] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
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

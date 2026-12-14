package store

import (
	"context"
	"database/sql"
	"path/filepath"
)

// migrationsTable is the table the migrations record themselves in.
const migrationsTable = "__drizzle_migrations"

// StoreInspection is what a store file holds, read without opening it as a store.
type StoreInspection struct {
	// Tables is the name of every table in the file.
	Tables map[string]struct{}
	// Applied is how many migrations the file records. It is 0 when the file has no migrations table.
	Applied int64
}

// InspectStoreFile reads the tables of a store file and the migrations it records, read-only.
func InspectStoreFile(file string) (StoreInspection, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file)+"?mode=ro")
	if err != nil {
		return StoreInspection{}, err
	}
	defer db.Close()
	ctx := context.Background()
	rows, err := db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		return StoreInspection{}, err
	}
	defer rows.Close()
	inspection := StoreInspection{Tables: map[string]struct{}{}}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return StoreInspection{}, err
		}
		inspection.Tables[name] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return StoreInspection{}, err
	}
	if _, recorded := inspection.Tables[migrationsTable]; recorded {
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) AS applied FROM "+migrationsTable).Scan(&inspection.Applied); err != nil {
			return StoreInspection{}, err
		}
	}
	return inspection, nil
}

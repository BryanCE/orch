package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// migrationsTable is the table the migrations record themselves in.
const migrationsTable = "__drizzle_migrations"

// storeInspection is what a store file holds, read without opening it as a store.
type storeInspection struct {
	// Tables is the name of every table in the file.
	Tables map[string]struct{}
	// Applied is how many migrations the file records. It is 0 when the file has no migrations table.
	Applied int64
}

// InspectStoreFile reads the tables of a store file and the migrations it records, read-only.
func InspectStoreFile(file string) (inspection storeInspection, err error) {
	address, err := storeAddress(file, readOnly)
	if err != nil {
		return storeInspection{}, err
	}
	db, err := sql.Open("sqlite", address)
	if err != nil {
		return storeInspection{}, err
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close inspected store: %w", closeErr))
		}
	}()
	ctx := context.Background()
	rows, err := db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		return storeInspection{}, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close inspected store rows: %w", closeErr))
		}
	}()
	inspection = storeInspection{Tables: map[string]struct{}{}}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return storeInspection{}, err
		}
		inspection.Tables[name] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return storeInspection{}, err
	}
	if _, recorded := inspection.Tables[migrationsTable]; recorded {
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) AS applied FROM "+migrationsTable).Scan(&inspection.Applied); err != nil {
			return storeInspection{}, err
		}
	}
	return inspection, nil
}

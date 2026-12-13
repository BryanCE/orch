package store

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ReadCatalogues returns catalogues ordered by command.
func (s *Store) ReadCatalogues(ctx context.Context) (map[string]types.StoredCatalogue, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+CataloguesColumns+" FROM "+CataloguesTable+" ORDER BY command")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]types.StoredCatalogue)
	for rows.Next() {
		row, err := ScanCatalogues(rows.Scan)
		if err != nil {
			return nil, err
		}
		result[row.Command] = types.StoredCatalogue{Binary: row.Binary, At: float64(row.At), Stdout: row.Stdout}
	}
	return result, rows.Err()
}

// WriteCatalogue stores a nonempty command catalogue.
func (s *Store) WriteCatalogue(ctx context.Context, command string, entry types.StoredCatalogue) error {
	if entry.Stdout == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO catalogues (command, binary, at, stdout) VALUES (?, ?, ?, ?) ON CONFLICT(command) DO UPDATE SET binary = excluded.binary, at = excluded.at, stdout = excluded.stdout", command, entry.Binary, entry.At, entry.Stdout)
	return err
}

// ClearCatalogues removes every catalogue.
func (s *Store) ClearCatalogues(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM catalogues")
	return err
}

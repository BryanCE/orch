package store

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ReadCatalogues returns catalogues ordered by command.
func (s *Store) ReadCatalogues(ctx context.Context) (map[string]types.StoredCatalogue, error) {
	return queryMap(ctx, s.db, stmt("SELECT "+CataloguesColumns+" FROM "+CataloguesTable+" ORDER BY command"), ScanCatalogues, func(row CataloguesRow) (string, types.StoredCatalogue) {
		return row.Command, types.StoredCatalogue{Binary: orchd.OfPointer(row.Binary), At: float64(row.At), Stdout: row.Stdout}
	})
}

// WriteCatalogue stores a nonempty command catalogue.
func (s *Store) WriteCatalogue(ctx context.Context, command string, entry types.StoredCatalogue) error {
	if entry.Stdout == "" {
		return nil
	}
	_, err := s.db.Exec(ctx, stmt("INSERT INTO catalogues (command, binary, at, stdout) VALUES (?, ?, ?, ?) ON CONFLICT(command) DO UPDATE SET binary = excluded.binary, at = excluded.at, stdout = excluded.stdout", command, nullable(entry.Binary), entry.At, entry.Stdout))
	return err
}

// ClearCatalogues removes every catalogue.
func (s *Store) ClearCatalogues(ctx context.Context) error {
	_, err := s.db.Exec(ctx, stmt("DELETE FROM catalogues"))
	return err
}

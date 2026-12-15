package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// ListSpaces returns every space, by name then id.
func (s *Store) ListSpaces(ctx context.Context) ([]orchd.SpaceRow, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+SpacesColumns+" FROM "+SpacesTable+" ORDER BY name, id"), ScanSpaces)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.SpaceRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, orchd.SpaceRow{Id: row.ID, Name: row.Name})
	}
	return result, nil
}

// FindSpace returns the one space an id or a name points at.
func (s *Store) FindSpace(ctx context.Context, target string) (orchd.SpaceRow, error) {
	spaces, err := s.ListSpaces(ctx)
	if err != nil {
		return orchd.SpaceRow{}, err
	}
	matches := make([]orchd.SpaceRow, 0, 1)
	for _, space := range spaces {
		if space.Id == target || space.Name == target {
			matches = append(matches, space)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		ids := make([]string, len(matches))
		for i, row := range matches {
			ids[i] = row.Id
		}
		return orchd.SpaceRow{}, fmt.Errorf("Ambiguous space %q: %s.", target, strings.Join(ids, ", "))
	}
	return orchd.SpaceRow{}, fmt.Errorf("No space named or identified %q.", target)
}

// SpaceNameTaken reports whether a space has name, except for exceptID when provided.
func (s *Store) SpaceNameTaken(ctx context.Context, name string, exceptID *string) (bool, error) {
	query := "SELECT EXISTS (SELECT 1 FROM spaces WHERE name = ? AND (? IS NULL OR id <> ?))"
	var id any
	if exceptID != nil {
		id = *exceptID
	}
	var taken bool
	err := s.db.QueryRowContext(ctx, query, name, id, id).Scan(&taken)
	return taken, err
}

// InsertSpace inserts a space and records actorID only while that agent exists.
func (s *Store) InsertSpace(ctx context.Context, id, name string, actorID *string, now int64) error {
	var createdBy any
	if actorID != nil {
		var present int
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM agents WHERE id = ?)", *actorID).Scan(&present); err != nil {
			return err
		}
		if present != 0 {
			createdBy = *actorID
		}
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO spaces (id, name, created_by, created_at) VALUES (?, ?, ?, ?)", id, name, createdBy, now)
	return err
}

// RenameSpaceRow changes a space's name.
func (s *Store) RenameSpaceRow(ctx context.Context, id, name string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE spaces SET name = ? WHERE id = ?", name, id)
	return err
}

// DeleteSpaceRow deletes a space.
func (s *Store) DeleteSpaceRow(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM spaces WHERE id = ?", id)
	return err
}

// SpaceOccupied reports whether any agent is in the space now.
func (s *Store) SpaceOccupied(ctx context.Context, id string) (bool, error) {
	var occupied bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM agent_spaces WHERE space_id = ? AND until IS NULL)", id).Scan(&occupied)
	return occupied, err
}

// SpaceExists reports whether the store holds a space with this id.
func (s *Store) SpaceExists(ctx context.Context, spaceID string) (bool, error) {
	return spaceExists(ctx, s.db, spaceID)
}

// spaceExists reports whether the store holds a space with this id.
func spaceExists(ctx context.Context, q queryer, spaceID string) (bool, error) {
	return rowExists(ctx, q, SpacesTable, spaceID)
}

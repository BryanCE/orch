package store

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// homeTable returns the interval table that holds a subject's home, and the column that keys it.
// The branch is on the subject's kind, an orch noun, never on which plexer is answering.
func homeTable(subject types.HomeSubject) (table, key string) {
	if subject.Kind == types.HomeSubjectSpace {
		return SpacePlexersTable, "space_id"
	}
	return PackPlexersTable, "pack_id"
}

// HomeHandle returns this plexer's live home coordinate for a subject, or nil when it has none here:
// a home recorded in another plexer is not this one's to drive.
func (s *Store) HomeHandle(ctx context.Context, subject types.HomeSubject, plexerID string) (orchd.Optional[string], error) {
	table, key := homeTable(subject)
	handle, found, err := queryRow(ctx, s.db, stmt(fmt.Sprintf("SELECT handle FROM %s WHERE %s = ? AND plexer_id = ? AND until IS NULL", table, key), subject.ID, plexerID), scanValue[string])
	if err != nil || !found {
		return orchd.Optional[string]{}, err
	}
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(handle), nil
}

// RecordHome records a coordinate a plexer just handed back.
func (s *Store) RecordHome(ctx context.Context, subject types.HomeSubject, plexerID, handle string, now int64) error {
	if err := s.EnsurePlexer(ctx, plexerID, plexerID, nil); err != nil {
		return err
	}
	table, key := homeTable(subject)
	_, err := s.db.Exec(ctx, stmt(fmt.Sprintf("INSERT INTO %s (%s, since, until, plexer_id, handle) VALUES (?, ?, NULL, ?, ?)", table, key), subject.ID, now, plexerID, handle))
	return err
}

// ClearHome drops every home row for a subject. The partial unique index admits exactly one open
// interval, so a subject whose home is gone must leave no open row behind or the next open is refused.
func (s *Store) ClearHome(ctx context.Context, subject types.HomeSubject) error {
	table, key := homeTable(subject)
	_, err := s.db.Exec(ctx, stmt(fmt.Sprintf("DELETE FROM %s WHERE %s = ?", table, key), subject.ID))
	return err
}

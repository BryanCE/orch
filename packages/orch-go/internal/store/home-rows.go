package store

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// homeTable returns the interval table that holds a subject's home, and the column that keys it.
// The branch is on the subject's kind, an orch noun, never on which plexer is answering.
func homeTable(subject types.HomeSubject) (table, key string, err error) {
	switch subject.(type) {
	case types.SpaceHome:
		return SpacePlexersTable, "space_id", nil
	case types.PackHome:
		return PackPlexersTable, "pack_id", nil
	default:
		return "", "", fmt.Errorf("unknown home subject %T", subject)
	}
}

// HomeHandle returns this plexer's live home coordinate for a subject, or nil when it has none here:
// a home recorded in another plexer is not this one's to drive.
func (s *Store) HomeHandle(ctx context.Context, subject types.HomeSubject, plexerID types.BackendId) (orchd.Optional[string], error) {
	table, key, err := homeTable(subject)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	_, id := subject.Key()
	handle, found, err := queryRow(ctx, s.db, stmt(fmt.Sprintf("SELECT handle FROM %s WHERE %s = ? AND plexer_id = ? AND until IS NULL", table, key), id, plexerID), scanValue[string])
	if err != nil || !found {
		return orchd.Optional[string]{}, err
	}
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(handle), nil
}

// RecordHome records a coordinate a plexer just handed back.
func (s *Store) RecordHome(ctx context.Context, subject types.HomeSubject, plexerID types.BackendId, handle string, now int64) error {
	if err := s.EnsurePlexer(ctx, string(plexerID), string(plexerID), nil); err != nil {
		return err
	}
	table, key, err := homeTable(subject)
	if err != nil {
		return fmt.Errorf("record home: %w", err)
	}
	_, id := subject.Key()
	_, err = s.db.Exec(ctx, stmt(fmt.Sprintf("INSERT INTO %s (%s, since, until, plexer_id, handle) VALUES (?, ?, NULL, ?, ?)", table, key), id, now, plexerID, handle))
	return err
}

// ClearHome drops every home row for a subject. The partial unique index admits exactly one open
// interval, so a subject whose home is gone must leave no open row behind or the next open is refused.
func (s *Store) ClearHome(ctx context.Context, subject types.HomeSubject) error {
	table, key, err := homeTable(subject)
	if err != nil {
		return fmt.Errorf("clear home: %w", err)
	}
	_, id := subject.Key()
	_, err = s.db.Exec(ctx, stmt(fmt.Sprintf("DELETE FROM %s WHERE %s = ?", table, key), id))
	return err
}

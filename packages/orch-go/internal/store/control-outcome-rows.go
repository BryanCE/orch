package store

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// InsertControlOutcome records what an agent did with a control command.
func (s *Store) InsertControlOutcome(ctx context.Context, outcome types.ControlOutcomeRecord) error {
	if err := s.QueueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.ExecContext(ctx, "INSERT INTO control_outcomes (id, agent_id, command, requested, settled_at, error) VALUES (?, ?, ?, ?, ?, ?)", outcome.ID, outcome.AgentID, outcome.Command, string(outcome.Requested), outcome.SettledAt, outcome.Error)
		return err
	}); err != nil {
		return err
	}
	return nil
}

// DeleteControlOutcomesBefore removes outcomes settled before cutoff.
func (s *Store) DeleteControlOutcomesBefore(ctx context.Context, cutoff int64) (int64, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM control_outcomes WHERE settled_at < ?", cutoff)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	return count, err
}

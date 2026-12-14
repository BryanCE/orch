package store

import (
	"context"
	"database/sql"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

// SetReadOnly records that an agent is read-only, with its output directory.
func (s *Store) SetReadOnly(ctx context.Context, agentID string, now int64, readOnly policy.ReadOnly) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return SetReadOnlyIn(ctx, tx, agentID, now, readOnly) })
}

// SetReadOnlyIn records, inside tx, that an agent is read-only, with its output directory.
func SetReadOnlyIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, readOnly policy.ReadOnly) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO agent_read_only (agent_id, out_dir, set_at) VALUES (?, ?, ?)", agentID, readOnly.Out, now)
	return err
}

// ReadOnlyOf returns what a read-only agent is held to, or null when it is not read-only.
func (s *Store) ReadOnlyOf(ctx context.Context, agentID string) (*policy.ReadOnly, error) {
	outDir, found, err := queryRow(ctx, s.db, "SELECT out_dir FROM agent_read_only WHERE agent_id = ?", []any{agentID}, scanValue[*string])
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &policy.ReadOnly{Out: outDir}, nil
}

package store

import (
	"context"
	"database/sql"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SetReadOnly records that an agent is read-only, with its output directory.
func (s *Store) SetReadOnly(ctx context.Context, agentID types.AgentId, now int64, readOnly policy.ReadOnly) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setReadOnly(ctx, s.db, agentID, now, readOnly) })
}

// setReadOnly records,, that an agent is read-only, with its output directory.
func setReadOnly(ctx context.Context, q queryer, agentID types.AgentId, now int64, readOnly policy.ReadOnly) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO agent_read_only (agent_id, out_dir, set_at) VALUES (?, ?, ?)", agentID, nullable(readOnly.Out), now))
	return err
}

// ReadOnlyOf returns what a read-only agent is held to, or null when it is not read-only.
func (s *Store) ReadOnlyOf(ctx context.Context, agentID types.AgentId) (*policy.ReadOnly, error) {
	outDir, found, err := queryRow(ctx, s.db, stmt("SELECT out_dir FROM agent_read_only WHERE agent_id = ?", agentID), scanValue[sql.Null[string]])
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &policy.ReadOnly{Out: orchd.Maybe(outDir.V, outDir.Valid)}, nil
}

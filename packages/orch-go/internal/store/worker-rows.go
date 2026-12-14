package store

import (
	"context"
)

// SetWorker records that an agent was launched as a worker. Written once, with the agent's spawn.
func (s *Store) SetWorker(ctx context.Context, agentID string, now int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setWorker(ctx, s.db, agentID, now) })
}

// setWorker records,, that an agent was launched as a worker.
func setWorker(ctx context.Context, q queryer, agentID string, now int64) error {
	_, err := q.ExecContext(ctx, "INSERT INTO agent_workers (agent_id, set_at) VALUES (?, ?)", agentID, now)
	return err
}

// IsWorkerAgent reports whether the agent was launched as a worker.
func (s *Store) IsWorkerAgent(ctx context.Context, agentID string) (bool, error) {
	_, found, err := queryRow(ctx, s.db, "SELECT agent_id FROM agent_workers WHERE agent_id = ?", []any{agentID}, scanValue[string])
	return found, err
}

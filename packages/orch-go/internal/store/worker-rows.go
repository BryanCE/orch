package store

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SetWorker records that an agent was launched as a worker. Written once, with the agent's spawn.
func (s *Store) SetWorker(ctx context.Context, agentID types.AgentId, now int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setWorker(ctx, s.db, agentID, now) })
}

// setWorker records,, that an agent was launched as a worker.
func setWorker(ctx context.Context, q queryer, agentID types.AgentId, now int64) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO agent_workers (agent_id, set_at) VALUES (?, ?)", agentID, now))
	return err
}

// IsWorkerAgent reports whether the agent was launched as a worker.
func (s *Store) IsWorkerAgent(ctx context.Context, agentID types.AgentId) (bool, error) {
	_, found, err := queryRow(ctx, s.db, stmt("SELECT agent_id FROM agent_workers WHERE agent_id = ?", agentID), scanValue[string])
	return found, err
}

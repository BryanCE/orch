package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SetLane records the lane an agent drains. Written once, with the agent's spawn.
func (s *Store) SetLane(ctx context.Context, agentID types.AgentId, now int64, lane string) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setLane(ctx, s.db, agentID, now, lane) })
}

// setLane records,, the lane an agent drains.
func setLane(ctx context.Context, q queryer, agentID types.AgentId, now int64, lane string) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO agent_lanes (agent_id, lane, set_at) VALUES (?, ?, ?)", agentID, lane, now))
	return err
}

// LaneOf returns the lane an agent drains, or nil for an agent in no lane.
func (s *Store) LaneOf(ctx context.Context, agentID types.AgentId) (*string, error) {
	row, found, err := queryRow(ctx, s.db, stmt("SELECT "+AgentLanesColumns+" FROM agent_lanes WHERE agent_id = ?", agentID), ScanAgentLanes)
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if row.Lane == "" || js.Trim(row.Lane) != row.Lane {
		encoded, err := json.Marshal(row.Lane)
		if err != nil {
			return nil, fmt.Errorf("marshal malformed lane for agent %s: %w", agentID, err)
		}
		return nil, fmt.Errorf("Malformed lane for agent %s: %s", agentID, encoded)
	}
	value := row.Lane
	return &value, nil
}

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// SetLane records the lane an agent drains. Written once, with the agent's spawn.
func (s *Store) SetLane(ctx context.Context, agentID string, now int64, lane string) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return SetLaneIn(ctx, tx, agentID, now, lane) })
}

// SetLaneIn records, inside tx, the lane an agent drains.
func SetLaneIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, lane string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO agent_lanes (agent_id, lane, set_at) VALUES (?, ?, ?)", agentID, lane, now)
	return err
}

// LaneOf returns the lane an agent drains, or nil for an agent in no lane.
func (s *Store) LaneOf(ctx context.Context, agentID string) (*string, error) {
	row, found, err := queryRow(ctx, s.db, "SELECT "+AgentLanesColumns+" FROM agent_lanes WHERE agent_id = ?", []any{agentID}, ScanAgentLanes)
	if err != nil || !found {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if row.Lane == "" || js.Trim(row.Lane) != row.Lane {
		encoded, _ := json.Marshal(row.Lane)
		return nil, fmt.Errorf("Malformed lane for agent %s: %s", agentID, encoded)
	}
	value := row.Lane
	return &value, nil
}

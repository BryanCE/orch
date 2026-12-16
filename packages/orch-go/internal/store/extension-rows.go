package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SetExtension records the extension an agent runs.
func (s *Store) SetExtension(ctx context.Context, agentID types.AgentId, now int64, extension types.ExtensionName) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return setExtension(ctx, s.db, agentID, now, extension) })
}

// setExtension records,, the extension an agent runs.
func setExtension(ctx context.Context, q queryer, agentID types.AgentId, now int64, extension types.ExtensionName) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO agent_extensions (agent_id, extension, set_at) VALUES (?, ?, ?) ON CONFLICT(agent_id) DO UPDATE SET extension = excluded.extension, set_at = excluded.set_at", agentID, extension, now))
	return err
}

// AgentExtension returns the agent's recorded extension, or its harness default.
func (s *Store) AgentExtension(ctx context.Context, agentID types.AgentId, adapter types.AgentAdapter) (types.ExtensionRole, error) {
	extension, found, err := queryRow(ctx, s.db, stmt("SELECT extension FROM agent_extensions WHERE agent_id = ?", agentID), scanValue[types.ExtensionName])
	if !found && err == nil {
		if len(adapter.Extensions) > 0 {
			return adapter.Extensions[0], nil
		}
		return types.ExtensionRole{}, fmt.Errorf("harness %s offers no extensions", adapter.Id)
	}
	if err != nil {
		return types.ExtensionRole{}, err
	}
	for _, offered := range adapter.Extensions {
		if offered.Id == extension {
			return offered, nil
		}
	}
	encoded, err := json.Marshal(extension)
	if err != nil {
		return types.ExtensionRole{}, fmt.Errorf("marshal malformed extension for agent %s: %w", agentID, err)
	}
	return types.ExtensionRole{}, fmt.Errorf("Malformed extension for agent %s: %s", agentID, encoded)
}

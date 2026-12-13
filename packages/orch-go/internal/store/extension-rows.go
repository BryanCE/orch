package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SetExtension records the extension an agent runs.
func (s *Store) SetExtension(ctx context.Context, agentID string, now int64, extension string) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return SetExtensionIn(ctx, tx, agentID, now, extension) })
}

// SetExtensionIn records, inside tx, the extension an agent runs.
func SetExtensionIn(ctx context.Context, tx *sql.Tx, agentID string, now int64, extension string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO agent_extensions (agent_id, extension, set_at) VALUES (?, ?, ?) ON CONFLICT(agent_id) DO UPDATE SET extension = excluded.extension, set_at = excluded.set_at", agentID, extension, now)
	return err
}

// AgentExtension returns the agent's recorded extension, or its harness default.
func (s *Store) AgentExtension(ctx context.Context, agentID string, adapter types.AgentAdapter) (types.ExtensionRole, error) {
	var extension string
	err := s.db.QueryRowContext(ctx, "SELECT extension FROM agent_extensions WHERE agent_id = ?", agentID).Scan(&extension)
	if err == sql.ErrNoRows {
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
	encoded, _ := json.Marshal(extension)
	return types.ExtensionRole{}, fmt.Errorf("Malformed extension for agent %s: %s", agentID, encoded)
}

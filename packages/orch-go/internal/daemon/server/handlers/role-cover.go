package handlers

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// coversAgent reports whether a rule's `applies_to` names this agent's role.
func coversAgent(ctx context.Context, db *store.Store, appliesTo []types.Role, agent types.AgentId) (bool, error) {
	row, err := db.AgentByID(ctx, string(agent))
	if err != nil || row == nil {
		return false, err
	}
	role := types.Role(policy.RoleOf(struct {
		ID          types.AgentId `json:"id"`
		RootAgentID types.AgentId `json:"rootAgentId"`
	}{ID: row.ID, RootAgentID: row.RootAgentID}))
	for _, candidate := range appliesTo {
		if candidate == role {
			return true, nil
		}
	}
	return false, nil
}

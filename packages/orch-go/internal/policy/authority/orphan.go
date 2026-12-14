package authority

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"

	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// IsOrphan reports whether an agent has a spawner and no live holder. A root, like a terminal or a harness session, is never one.
func IsOrphan(ctx context.Context, probe processidentity.InstanceProbe, db *store.Store, agent types.AgentRow) (bool, error) {
	if agent.SpawnedBy == nil {
		return false, nil
	}
	lease, err := db.CurrentLease(ctx, agent.ID)
	if err != nil {
		return false, err
	}
	if lease == nil {
		return true, nil
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	live, err := processplace.RecordedProcessIsLive(probe, ctx, db, lease.OrchID, linked)
	return !live, err
}

// OrphanAgents returns every live orphan, by id.
func OrphanAgents(ctx context.Context, probe processidentity.InstanceProbe, db *store.Store) ([]types.UnleasedAgent, error) {
	agents, err := db.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	orphans := make([]types.UnleasedAgent, 0)
	for _, agent := range agents {
		orphan, err := IsOrphan(ctx, probe, db, agent)
		if err != nil {
			return nil, err
		}
		if orphan {
			orphans = append(orphans, types.UnleasedAgent{Id: agent.ID, Name: agent.Name})
		}
	}
	return orphans, nil
}

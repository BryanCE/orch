package project

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RecordedProject is the project directory agentId has on record: the one its launch decided, else the one it
// reported, which is how an agent orch did not launch says it. Null when it has neither yet.
func RecordedProject(ctx context.Context, db *store.Store, agentID types.AgentId) (orchd.Optional[string], error) {
	project, err := db.ProjectOf(ctx, agentID)
	if err != nil || project.Set {
		return project, err
	}
	status, err := db.SelectAgentStatus(ctx, agentID)
	if err != nil || status == nil {
		return orchd.Optional[string]{}, err
	}
	return status.Project, nil
}

// ProjectDirectory is the project directory agent has recorded, else fallback.
// A spawn takes its spawner's project, or the directory the human asked from; a relaunch takes
// the agent's project. It is never orchd's own directory.
func ProjectDirectory(ctx context.Context, db *store.Store, agent orchd.Optional[string], fallback string) (string, error) {
	if !agent.Set {
		return fallback, nil
	}
	project, err := RecordedProject(ctx, db, types.AgentId(agent.Value))
	return project.Else(fallback).Value, err
}

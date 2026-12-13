package project

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// RecordedProject is the project directory agentId has on record: the one its launch decided, else the one it
// reported, which is how an agent orch did not launch says it. Null when it has neither yet.
func RecordedProject(ctx context.Context, db *store.Store, agentID string) (*string, error) {
	project, err := db.ProjectOf(ctx, agentID)
	if err != nil || project != nil {
		return project, err
	}
	status, err := db.SelectAgentStatus(ctx, agentID)
	if err != nil || status == nil {
		return nil, err
	}
	return status.Project, nil
}

// ProjectDirectory is the project directory agent has recorded, else fallback.
// A spawn takes its spawner's project, or the directory the human asked from; a relaunch takes
// the agent's project. It is never orchd's own directory.
func ProjectDirectory(ctx context.Context, db *store.Store, agent *string, fallback string) (string, error) {
	if agent == nil {
		return fallback, nil
	}
	project, err := RecordedProject(ctx, db, *agent)
	if err != nil {
		return "", err
	}
	if project == nil {
		return fallback, nil
	}
	return *project, nil
}

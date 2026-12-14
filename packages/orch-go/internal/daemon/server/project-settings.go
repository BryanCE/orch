package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/project"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AgentProjectDirectory is the project directory agentID belongs to: the one on record, else,
// for an agent orch did not launch and that has not reported yet, its spawner's or its directory.
// Null for an agent orch has no row for.
func AgentProjectDirectory(ctx context.Context, state *DaemonState, agentID string) (*string, error) {
	db := state.Store.Get()
	recorded, err := project.RecordedProject(ctx, db, agentID)
	if err != nil || recorded != nil {
		return recorded, err
	}
	view, err := db.AgentView(ctx, agentID)
	if err != nil || view == nil {
		return nil, err
	}
	var spawner *string
	if view.SpawnedBy != nil && *view.SpawnedBy != "" {
		spawner = view.SpawnedBy
	}
	directory, err := project.ProjectDirectory(ctx, db, spawner, view.Environment.Cwd)
	if err != nil {
		return nil, err
	}
	return &directory, nil
}

// AgentProjectSettings returns the settings of the project agentID belongs to, read now. An agent
// orch has no row for reads the global file alone.
func AgentProjectSettings(ctx context.Context, state *DaemonState, agentID string) (types.ProjectSettings, error) {
	directory, err := AgentProjectDirectory(ctx, state, agentID)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	return state.Services.SettingsFor(directory)
}

// AgentSettings returns the merged settings of agentID's project. An invalid project file leaves
// the global file's.
func AgentSettings(ctx context.Context, state *DaemonState, agentID string) (types.OrchSettings, error) {
	settings, err := AgentProjectSettings(ctx, state, agentID)
	if err != nil {
		return types.OrchSettings{}, err
	}
	return settings.Settings, nil
}

// GlobalSettings returns every key of the global file alone: for an orchd read that serves no
// one project.
func GlobalSettings(ctx context.Context, state *DaemonState) (types.OrchSettings, error) {
	settings, err := state.Services.SettingsFor(nil)
	if err != nil {
		return types.OrchSettings{}, err
	}
	return settings.Settings, nil
}

// LockRulingSettings returns the lists a lock ruling reads: the asking agent's project's, and the
// directory asked from when no agent orch knows asks, which is the human's own orch lock.
// An invalid project file leaves the global file's lists.
func LockRulingSettings(ctx context.Context, state *DaemonState, agent *string, cwd string) (types.OrchSettings, error) {
	var directory *string
	if agent != nil {
		var err error
		directory, err = AgentProjectDirectory(ctx, state, *agent)
		if err != nil {
			return types.OrchSettings{}, err
		}
	}
	if directory == nil {
		directory = &cwd
	}
	settings, err := state.Services.SettingsFor(directory)
	if err != nil {
		return types.OrchSettings{}, err
	}
	return settings.Settings, nil
}

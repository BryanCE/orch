package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// WorkerText wraps work with the caller context, stored agent context, and project rules.
func WorkerText(getenv func(string) string, ctx context.Context, state *DaemonState, agentID string, project types.ProjectSettings, text string, worker orchd.WorkerRequest, extra types.WorkerHeaderContext, launching *types.ExtensionRole) (string, error) {
	var adapter *types.AgentAdapter
	if worker.Harness != nil {
		foundAdapter, found := adapters.GetAdapter(*worker.Harness, state.PackageRoot(), state.Store.Get(), state.Presence)
		if found {
			adapter = foundAdapter
		}
	}

	extension := launching
	if extension == nil && adapter != nil {
		stored, err := state.Store.Get().AgentExtension(ctx, agentID, *adapter)
		if err != nil {
			return "", err
		}
		extension = &stored
	}

	projectSettings, err := settings.ValidProjectSettings(project)
	if err != nil {
		return "", err
	}
	appended, err := settings.AppendedEntries(project, string(state.Services.Settings.File()))
	if err != nil {
		return "", err
	}
	storedContext, err := storedHeaderContext(ctx, state.Directory, agentID, state.Store.Get())
	if err != nil {
		return "", err
	}
	context := mergeWorkerHeaderContext(worker.Context, storedContext, extra, workerprompt.WorkerRules(projectSettings), appended)
	return workerprompt.WorkerPrompt(getenv, text, false, extension, context), nil
}

func mergeWorkerHeaderContext(caller orchd.WorkerCallerContext, stored, extra types.WorkerHeaderContext, rules types.WorkerRules, appended []types.PromptEntry) types.WorkerHeaderContext {
	context := types.WorkerHeaderContext{WorkerCallerContext: caller, WorkerRules: rules}
	if stored.ReadOnly != nil {
		context.ReadOnly = stored.ReadOnly
	}
	if extra.ReadOnly != nil {
		context.ReadOnly = extra.ReadOnly
	}
	context.AppendedEntries = appended
	return context
}

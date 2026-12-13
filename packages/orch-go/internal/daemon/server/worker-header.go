package server

import (
	"context"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// daemonPackageRoot is the installed package directory above the running orchd's executable.
func daemonPackageRoot() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return util.PackageRoot(executable)
}

// WorkerText wraps work with the caller context, stored agent context, and project rules.
func WorkerText(getenv func(string) string, ctx context.Context, state *DaemonState, agentID string, project types.ProjectSettings, text string, worker orchd.WorkerRequest, extra types.WorkerHeaderContext, launching *types.ExtensionRole) (string, error) {
	var adapter *types.AgentAdapter
	if worker.Harness != nil {
		packageRoot, err := daemonPackageRoot()
		if err != nil {
			return "", err
		}
		foundAdapter, found := adapters.GetAdapter(string(*worker.Harness), packageRoot, state.Store.Get())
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
	storedContext, err := StoredHeaderContext(ctx, state.Directory, agentID, state.Store.Get())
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

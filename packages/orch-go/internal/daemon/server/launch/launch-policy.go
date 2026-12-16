package launch

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// launchRefusal builds the error a caller throws for a refused launch: each path keeps its own error class.
type launchRefusal func(message string) error

// RequireReadOnlyAble refuses a read-only launch on a harness that cannot refuse a tool call: the agent would run with
// every tool. The one message every path gives, naming the harnesses that can.
func RequireReadOnlyAble(adapter types.AgentAdapter, name string, readOnly *policy.ReadOnly, refusal launchRefusal, packageRoot string, book *presence.Book) error {
	if readOnly == nil || hasReadOnlyRole(adapter) {
		return nil
	}
	able := make([]string, 0, len(orchd.AdapterIdValues))
	for _, id := range orchd.AdapterIdValues {
		candidate, err := admission.ResolveAdapterOrDie(id, packageRoot, book)
		if err != nil {
			return err
		}
		if hasReadOnlyRole(candidate) {
			able = append(able, string(id))
		}
	}
	return refusal(fmt.Sprintf("%s cannot run %s read-only: orch has no way to refuse its tool calls. Launch it on one of: %s.", adapter.Id, name, strings.Join(able, ", ")))
}

func hasReadOnlyRole(adapter types.AgentAdapter) bool {
	vocabulary := adapter.ReadOnly.Tools
	return vocabulary.PathField != "" || len(vocabulary.Reads) > 0 || len(vocabulary.Writes) > 0 || len(vocabulary.Shells) > 0
}

// LaunchPolicy returns the launch's policy from its project's settings, writing nothing: for a preview, and inside prepareLaunch.
func launchPolicy(ctx context.Context, services types.DaemonServices, request types.LaunchRequest, refusal launchRefusal, packageRoot string, book *presence.Book) (types.LaunchPolicy, error) {
	adapter, readOnly := request.Adapter, request.ReadOnly
	if err := RequireReadOnlyAble(adapter, request.Name, readOnly, refusal, packageRoot, book); err != nil {
		return types.LaunchPolicy{}, err
	}
	projectSettings, err := services.SettingsFor(orchd.Some(request.Project))
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	config := projectSettings.Settings
	base := policy.WorkerPolicyFrom(config)
	if readOnly != nil && hasReadOnlyRole(adapter) {
		base = policy.ReadOnlyPolicy(config, *readOnly, adapter.ReadOnly.Tools)
	}
	offered, err := admission.OfferedModels(services.Models, packageRoot, book)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	workers := policy.WithLaunchPoints(base, offered)
	tools := policy.PolicyTools(workers)
	env := make(map[string]string, len(config.Agents.Env))
	for key, value := range config.Agents.Env {
		env[key] = value
	}
	for key, value := range policy.PolicyEnv(adapter, request.Model, &workers) {
		env[key] = value
	}
	for key, value := range policy.RoleEnv(!request.Worker) {
		env[key] = value
	}
	var chosen orchd.Optional[string]
	if value, ok := config.Defaults.Extensions[adapter.Id]; ok {
		chosen = orchd.Some(value)
	}
	extension, err := shared.SpawnExtension(ctx, adapter, chosen, config.Timeouts.AdapterCommandMS, refusal)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	return types.LaunchPolicy{Workers: workers, Tools: tools, Env: env, AllowedModels: settings.AllowedModelPatterns(config, adapter.Id), Extension: string(extension.Id), Worker: request.Worker}, nil
}

// RefreshShim brings a harness's shim up to the global file's settings. A launch does it through PrepareLaunch;
// a reload, which sends a running agent text to pick up new code, does it on its own.
func RefreshShim(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter) error {
	install, err := state.Services.GlobalSettings()
	if err != nil {
		return err
	}
	doctor.RefreshStaleShims(ctx, state.Directory, state.Services.Logger, []string{string(adapter.Id)}, &install, state.PackageRoot(), state.Presence)
	return nil
}

// PrepareLaunch refreshes the harness's shim, then builds the launch's policy. Every launch on this host calls it once,
// before it opens any place for the agent.
func PrepareLaunch(ctx context.Context, state *server.DaemonState, request types.LaunchRequest, refusal launchRefusal) (types.LaunchPolicy, error) {
	if err := RefreshShim(ctx, state, request.Adapter); err != nil {
		return types.LaunchPolicy{}, err
	}
	return launchPolicy(ctx, state.Services, request, refusal, state.PackageRoot(), state.Presence)
}

func relaunchProject(ctx context.Context, state *server.DaemonState, view orchd.AgentView) (string, error) {
	project, err := server.AgentProjectDirectory(ctx, state, types.AgentId(view.Id))
	return project.Else(view.Environment.Cwd).Value, err
}

// PrepareRelaunch prepares an existing agent's launch from its recorded project, read-only request, role and extension.
// On its recorded harness it keeps its recorded extension; on another it takes the one a spawn there would.
func PrepareRelaunch(ctx context.Context, state *server.DaemonState, view orchd.AgentView, adapter types.AgentAdapter, model orchd.Optional[string]) (types.LaunchPolicy, error) {
	project, err := relaunchProject(ctx, state, view)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	db := state.Store.Get()
	readOnly, err := db.ReadOnlyOf(ctx, types.AgentId(view.Id))
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	worker, err := db.IsWorkerAgent(ctx, types.AgentId(view.Id))
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	request := types.LaunchRequest{Adapter: adapter, Project: project, Model: model, Name: view.Name, ReadOnly: readOnly, Worker: worker}
	launch, err := PrepareLaunch(ctx, state, request, func(message string) error { return refusal.CommandRefusal{Message: message} })
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	if string(view.HarnessId) == string(adapter.Id) {
		extension, err := db.AgentExtension(ctx, types.AgentId(view.Id), adapter)
		if err != nil {
			return types.LaunchPolicy{}, err
		}
		launch.Extension = string(extension.Id)
	}
	return launch, nil
}

// RestartOpts builds spawn opts shared by restarts, form switches and relaunches in place.
func RestartOpts(ctx context.Context, state *server.DaemonState, agent types.HereAgent, view orchd.AgentView, launch types.LaunchPolicy, tuning policy.AgentTuning, form orchd.FormId) (types.BackendSpawnOpts, error) {
	worktree, err := state.Store.Get().WorktreeOf(ctx, agent)
	if err != nil {
		return types.BackendSpawnOpts{}, err
	}
	project, err := relaunchProject(ctx, state, view)
	if err != nil {
		return types.BackendSpawnOpts{}, err
	}
	model := tuning.Model
	var selectedThinking orchd.Optional[types.ThinkingLevel]
	if tuning.Thinking.Set && policy.IsThinkingLevel(tuning.Thinking.Value) {
		selectedThinking = orchd.Some(types.ThinkingLevel(tuning.Thinking.Value))
	}
	return types.BackendSpawnOpts{
		Worktree: worktree, Form: types.FormId(form), Key: orchd.Some(view.Id), Name: orchd.Some(view.Name),
		OrchDir: state.Directory, Project: project, Cwd: view.Environment.Cwd,
		Model: model, Thinking: selectedThinking, AllowedModels: launch.AllowedModels,
		Workers: &launch.Workers, Tools: launch.Tools, Env: launch.Env, Extension: orchd.Some(launch.Extension), Worker: orchd.Some(launch.Worker),
	}, nil
}

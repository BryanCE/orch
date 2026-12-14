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
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LaunchRefusal builds the error a caller throws for a refused launch: each path keeps its own error class.
type LaunchRefusal func(message string) error

// RequireReadOnlyAble refuses a read-only launch on a harness that cannot refuse a tool call: the agent would run with
// every tool. The one message every path gives, naming the harnesses that can.
func RequireReadOnlyAble(adapter types.AgentAdapter, name string, readOnly *policy.ReadOnly, refusal LaunchRefusal, packageRoot string, db *store.Store) error {
	if readOnly == nil || hasReadOnlyRole(adapter) {
		return nil
	}
	able := make([]string, 0, len(types.ADAPTER_IDS))
	for _, id := range types.ADAPTER_IDS {
		candidate, err := admission.ResolveAdapterOrDie(string(id), packageRoot, db)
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
func launchPolicy(services types.DaemonServices, request types.LaunchRequest, refusal LaunchRefusal, packageRoot string, db *store.Store) (types.LaunchPolicy, error) {
	adapter, err := adapterFrom(request.Adapter)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	readOnly, err := readOnlyFrom(request.ReadOnly)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	if err := RequireReadOnlyAble(adapter, request.Name, readOnly, refusal, packageRoot, db); err != nil {
		return types.LaunchPolicy{}, err
	}
	projectSettings, err := services.SettingsFor(&request.Project)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	settings := projectSettings.Settings
	base := policy.WorkerPolicyFrom(settings)
	if readOnly != nil && hasReadOnlyRole(adapter) {
		base = policy.ReadOnlyPolicy(settings, *readOnly, adapter.ReadOnly.Tools)
	}
	offered, err := admission.OfferedModels(services.Models, packageRoot, db)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	workers := policy.WithLaunchPoints(base, offered)
	tools := policy.PolicyTools(workers)
	env := make(map[string]string, len(settings.Agents.Env))
	for key, value := range settings.Agents.Env {
		env[key] = value
	}
	for key, value := range policy.PolicyEnv(adapter, request.Model, &workers) {
		env[key] = value
	}
	for key, value := range policy.RoleEnv(!request.Worker) {
		env[key] = value
	}
	preferredModels := settings.Models.Preferred[adapter.Id]
	var chosen *string
	if value, ok := settings.Defaults.Extensions[adapter.Id]; ok {
		chosen = &value
	}
	extension, err := shared.SpawnExtension(adapter, chosen, settings.Timeouts.AdapterCommandMS, refusal)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	return types.LaunchPolicy{Workers: workers, Tools: tools, Env: env, PreferredModels: preferredModels, Extension: extension.Id, Worker: request.Worker}, nil
}

// RefreshShim brings a harness's shim up to the global file's settings. A launch does it through PrepareLaunch;
// a reload, which sends a running agent text to pick up new code, does it on its own.
func RefreshShim(ctx context.Context, state *server.DaemonState, adapter types.AgentAdapter) error {
	install, err := server.GlobalSettings(ctx, state)
	if err != nil {
		return err
	}
	doctor.RefreshStaleShims(state.Directory, state.Services.Logger, []string{string(adapter.Id)}, &install, state.PackageRoot(), state.Store.Get())
	return nil
}

// PrepareLaunch refreshes the harness's shim, then builds the launch's policy. Every launch on this host calls it once,
// before it opens any place for the agent.
func PrepareLaunch(ctx context.Context, state *server.DaemonState, request types.LaunchRequest, refusal LaunchRefusal) (types.LaunchPolicy, error) {
	adapter, err := adapterFrom(request.Adapter)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	if err := RefreshShim(ctx, state, adapter); err != nil {
		return types.LaunchPolicy{}, err
	}
	return launchPolicy(state.Services, request, refusal, state.PackageRoot(), state.Store.Get())
}

func relaunchProject(ctx context.Context, state *server.DaemonState, view orchd.AgentView) (string, error) {
	project, err := server.AgentProjectDirectory(ctx, state, view.Id)
	if err != nil {
		return "", err
	}
	if project != nil {
		return *project, nil
	}
	return view.Environment.Cwd, nil
}

// PrepareRelaunch prepares an existing agent's launch from its recorded project, read-only request, role and extension.
// On its recorded harness it keeps its recorded extension; on another it takes the one a spawn there would.
func PrepareRelaunch(ctx context.Context, state *server.DaemonState, view orchd.AgentView, adapter types.AgentAdapter, model *string) (types.LaunchPolicy, error) {
	project, err := relaunchProject(ctx, state, view)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	db := state.Store.Get()
	readOnly, err := db.ReadOnlyOf(ctx, view.Id)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	worker, err := db.IsWorkerAgent(ctx, view.Id)
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	request := types.LaunchRequest{Adapter: adapter, Project: project, Model: model, Name: view.Name, ReadOnly: readOnly, Worker: worker}
	launch, err := PrepareLaunch(ctx, state, request, func(message string) error { return refusal.CommandRefusal{Message: message} })
	if err != nil {
		return types.LaunchPolicy{}, err
	}
	if string(view.HarnessId) == string(adapter.Id) {
		extension, err := db.AgentExtension(ctx, view.Id, adapter)
		if err != nil {
			return types.LaunchPolicy{}, err
		}
		launch.Extension = extension.Id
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
	var selectedThinking *types.ThinkingLevel
	if tuning.Thinking != nil && policy.IsThinkingLevel(*tuning.Thinking) {
		thinking := types.ThinkingLevel(*tuning.Thinking)
		selectedThinking = &thinking
	}
	return types.BackendSpawnOpts{
		Worktree: worktree, Form: types.FormId(form), Key: &view.Id, Name: &view.Name,
		OrchDir: state.Directory, Project: project, Cwd: &view.Environment.Cwd,
		Model: model, Thinking: selectedThinking, PreferredModels: launch.PreferredModels,
		Workers: &launch.Workers, Tools: launch.Tools, Env: launch.Env, Extension: &launch.Extension, Worker: &launch.Worker,
	}, nil
}

func adapterFrom(value any) (types.AgentAdapter, error) {
	switch adapter := value.(type) {
	case types.AgentAdapter:
		return adapter, nil
	case *types.AgentAdapter:
		if adapter != nil {
			return *adapter, nil
		}
	}
	return types.AgentAdapter{}, fmt.Errorf("launch request has no adapter")
}

func readOnlyFrom(value any) (*policy.ReadOnly, error) {
	if value == nil {
		return nil, nil
	}
	switch readOnly := value.(type) {
	case policy.ReadOnly:
		return &readOnly, nil
	case *policy.ReadOnly:
		return readOnly, nil
	default:
		return nil, fmt.Errorf("launch request has invalid read-only policy")
	}
}

package admission

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// OfferedModels returns the models each harness offers now, read from orchd's catalogue.
func OfferedModels(catalogue types.ModelCatalogue, packageRoot string, db *store.Store, book *presence.Book) (policy.OfferedModels, error) {
	offered := policy.OfferedModels{}
	for _, harness := range orchd.AdapterIdValues {
		adapter, err := adapters.ResolveAdapter(harness, packageRoot, db, book)
		if err != nil {
			return nil, err
		}
		if adapter.Models != nil {
			offered[string(harness)] = adapter.Models.ListModels(catalogue)
		} else {
			offered[string(harness)] = nil
		}
	}
	return offered, nil
}

// ResolveAdapterOrDie returns the adapter for a harness id, or a refusal naming the supported ones.
func ResolveAdapterOrDie(id string, packageRoot string, db *store.Store, book *presence.Book) (types.AgentAdapter, error) {
	adapter, err := adapters.ResolveAdapter(types.AdapterId(id), packageRoot, db, book)
	if err != nil {
		return types.AgentAdapter{}, refusal.NewSpawnRefusalError(util.ErrorMessage(err))
	}
	return adapter, nil
}

// LaunchTuning is the model and thinking level a restart runs on.
type LaunchTuning struct {
	Model    *string
	Thinking *types.ThinkingLevel
}

// LaunchArgv returns the argv a restart under launch runs: the harness's worker launch when it has
// one. The harness may write its launch config under orchDir.
func LaunchArgv(adapter types.AgentAdapter, launch types.LaunchPolicy, tuning LaunchTuning, orchDir types.OrchDir) ([]string, error) {
	dir := orchDir
	worker := launch.Worker
	workers := launch.Workers
	opts := types.SpawnOpts{
		Model: tuning.Model, Thinking: tuning.Thinking, PreferredModels: launch.PreferredModels,
		Tools: launch.Tools, Workers: &workers, Worker: &worker, OrchDir: &dir,
	}
	if adapter.WorkerLaunch != nil {
		argv, err := adapter.WorkerLaunch.RestrictedInteractiveArgv(opts)
		if err != nil || argv != nil {
			return argv, err
		}
	}
	return adapter.Harness.InteractiveArgv(opts)
}

// AdmitLaunchModel enforces orch's model policy at the launch's side-effect gate and returns the
// spec the launch runs on: a short name comes back expanded, a full spec comes back as is.
func AdmitLaunchModel(settings types.OrchSettings, adapterID types.AdapterId, catalogue types.ModelCatalogue, model string, packageRoot string, db *store.Store, book *presence.Book) (string, error) {
	adapter, err := ResolveAdapterOrDie(string(adapterID), packageRoot, db, book)
	if err != nil {
		return "", err
	}
	admitted, err := placement.AdmitModel(settings, adapter, catalogue, model)
	if err != nil {
		return "", refusal.NewSpawnRefusalError(util.ErrorMessage(err))
	}
	return admitted, nil
}

// modelOn returns the model as harness names it: `<harness>/<model>` is `<model>` to that harness.
func modelOn(harness types.AdapterId, model string) string {
	if strings.HasPrefix(model, string(harness)+"/") {
		return model[len(harness)+1:]
	}
	return model
}

type otherHarness struct {
	harness types.AdapterId
	model   string
}

// otherHarnessFor finds another enabled harness that admits model, and the model in its own vocabulary.
func otherHarnessFor(settings types.OrchSettings, catalogue types.ModelCatalogue, current types.AdapterId, model string, packageRoot string, db *store.Store, book *presence.Book) (*otherHarness, error) {
	for _, harness := range settings.Enabled.Adapters {
		if harness == current {
			continue
		}
		adapter, err := ResolveAdapterOrDie(string(harness), packageRoot, db, book)
		if err != nil {
			continue
		}
		admitted, err := placement.AdmitModel(settings, adapter, catalogue, modelOn(harness, model))
		if err != nil {
			continue
		}
		return &otherHarness{harness: harness, model: admitted}, nil
	}
	return nil, nil
}

// admitAgentModel admits a model for a running agent, which keeps its harness. A refusal names the
// harness that offers it.
func admitAgentModel(settings types.OrchSettings, adapterID types.AdapterId, catalogue types.ModelCatalogue, model, name string, packageRoot string, db *store.Store, book *presence.Book) (string, error) {
	adapter, err := ResolveAdapterOrDie(string(adapterID), packageRoot, db, book)
	if err != nil {
		return "", err
	}
	admitted, err := placement.AdmitModel(settings, adapter, catalogue, model)
	if err == nil {
		return admitted, nil
	}
	other, otherErr := otherHarnessFor(settings, catalogue, adapterID, model, packageRoot, db, book)
	if otherErr != nil {
		return "", otherErr
	}
	hint := ""
	if other != nil {
		hint = " " + name + " runs " + string(adapterID) + ", and only a restart changes its harness. Run orch restart " + name + " --harness " + string(other.harness) + " --model " + other.model + ", then try again."
	}
	return "", refusal.NewSpawnRefusalError(util.ErrorMessage(err) + hint)
}

// AdmitModelFor answers admit-model: the spec a model runs as on a harness, admitted by orchd's
// policy and catalogue, and whether a running session of that harness can change its model.
// Naming an agent asks for the running-agent refusal, which points at the harness that offers the model.
func AdmitModelFor(ctx context.Context, state *server.DaemonState, packageRoot string, params wire.AdmitModelParams) (wire.AdmitModelResult, error) {
	models := state.Services.Models
	db := state.Store.Get()
	var current types.OrchSettings
	var err error
	if params.Agent == nil {
		current, err = server.GlobalSettings(ctx, state)
	} else {
		current, err = server.AgentSettings(ctx, state, *params.Agent)
	}
	if err != nil {
		return wire.AdmitModelResult{}, err
	}
	var model string
	if params.Agent == nil {
		model, err = AdmitLaunchModel(current, params.Harness, models, params.Model, packageRoot, db, state.Presence)
	} else {
		model, err = admitAgentModel(current, params.Harness, models, params.Model, *params.Agent, packageRoot, db, state.Presence)
	}
	if err != nil {
		return wire.AdmitModelResult{}, err
	}
	// A running agent driven through a link orchd holds takes a new model when its link does.
	linked := false
	if params.Agent != nil {
		linked, err = links.LinkTakes(ctx, db, state.Presence, *params.Agent, "model")
		if err != nil {
			return wire.AdmitModelResult{}, err
		}
	}
	adapter, err := ResolveAdapterOrDie(string(params.Harness), packageRoot, db, state.Presence)
	if err != nil {
		return wire.AdmitModelResult{}, err
	}
	extension, err := pinnedExtension(ctx, state, current, adapter, params.Agent)
	if err != nil {
		return wire.AdmitModelResult{}, err
	}
	return wire.AdmitModelResult{Model: model, TakesModel: shared.TakesModel(adapter, extension) || linked}, nil
}

// pinnedExtension returns the extension a model pin meets: the named agent's, else the one a launch
// on these settings runs.
func pinnedExtension(ctx context.Context, state *server.DaemonState, settings types.OrchSettings, adapter types.AgentAdapter, agent *string) (types.ExtensionRole, error) {
	if agent == nil {
		var chosen *string
		if value, ok := settings.Defaults.Extensions[adapter.Id]; ok {
			chosen = &value
		}
		return shared.SpawnExtension(adapter, chosen, settings.Timeouts.AdapterCommandMS, refusal.NewSpawnRefusalError)
	}
	db := state.Store.Get()
	target, err := links.NormalizeControlTarget(ctx, db, *agent)
	if err != nil {
		return types.ExtensionRole{}, err
	}
	id, err := shared.AgentIdFromRow(target)
	if err != nil {
		return types.ExtensionRole{}, err
	}
	return db.AgentExtension(ctx, id, adapter)
}

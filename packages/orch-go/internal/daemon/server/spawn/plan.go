// Package spawn is what one spawn launches, planned by orchd from what the CLI asked for and orchd's
// own settings: the plexer, each agent's harness and form, and the worktree intent.
package spawn

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// SpawnAgentPlan is one agent a spawn launches. Its Form is nil for an agent on a linked host,
// whose orchd resolves the form.
type SpawnAgentPlan = types.SpawnAgentPlan

// SpawnSettings is what one spawn launches.
type SpawnSettings = types.SpawnSettings

// LocalSpawnAgentPlan is an agent launched here: its form and the backend that holds it are resolved.
type LocalSpawnAgentPlan struct {
	SpawnAgentPlan
	Form types.FormId
}

// farSpawnAgentPlan is an agent on a linked host: that host's orchd resolves its form.
type farSpawnAgentPlan = types.SpawnAgentPlan

// SelectBackend returns the plexer a launch names, else the configured one, else the first that can take an agent.
func SelectBackend(backends *registry.Registry, explicit *string, settings types.OrchSettings) (types.Backend[types.BackendHandle], error) {
	var configured *string
	if settings.Defaults.Backend != nil {
		value := string(*settings.Defaults.Backend)
		configured = &value
	}
	backend, err := backends.ResolveBackend(context.Background(), registry.ResolveBackendOptions{Explicit: explicit, Configured: configured})
	if err != nil {
		return nil, refusal.NewSpawnRefusalError(util.ErrorMessage(err))
	}
	return registry.AgentBackend(context.Background(), backend)
}

// selectedForm is the form a launch runs and the backend that holds it.
type selectedForm struct {
	Form    types.FormId
	Backend types.Backend[types.BackendHandle]
}

// SelectSpawnForm matches an agent's selected form to the stdio a backend offers.
func SelectSpawnForm(requested *types.FormId, defaults map[types.AdapterId]types.FormId, adapter types.AgentAdapter, backend, held types.Backend[types.BackendHandle]) (selectedForm, error) {
	var selected *types.FormId
	switch {
	case requested != nil:
		selected = requested
	default:
		if form, ok := defaults[adapter.Id]; ok {
			selected = &form
		} else if adapter.PreferredForm != nil {
			selected = adapter.PreferredForm
		}
	}
	if selected == nil {
		form := types.NativeForm(backend.Offers())
		if form == nil {
			return selectedForm{}, refusal.NewSpawnRefusalError("no backend here runs a native form")
		}
		return selectedForm{Form: *form, Backend: backend}, nil
	}
	supported := map[types.FormId]bool{
		types.FormIdTui:     true,
		types.FormIdOneshot: true,
		types.FormIdAcp:     adapter.Acp != nil,
		types.FormIdServer:  adapter.Server != nil,
	}
	if !supported[*selected] {
		return selectedForm{}, refusal.NewSpawnRefusalError("harness " + string(adapter.Id) + " has no " + string(*selected) + " form")
	}
	if types.OffersForm(backend.Offers(), *selected) {
		return selectedForm{Form: *selected, Backend: backend}, nil
	}
	if types.OffersForm(held.Offers(), *selected) {
		return selectedForm{Form: *selected, Backend: held}, nil
	}
	return selectedForm{}, refusal.NewSpawnRefusalError("no backend here runs the " + string(*selected) + " form")
}

// plexerRequested is the plexer a spawn asks for, and whether the human chose it.
type plexerRequested struct {
	Backend       types.Backend[types.BackendHandle]
	BackendChosen bool
}

// PlexerRequest returns the plexer a spawn asks for, and whether the human chose it: the one
// reading both spawn paths share.
func PlexerRequest(backends *registry.Registry, params wire.SpawnParams, settings types.OrchSettings) (plexerRequested, error) {
	var backend types.Backend[types.BackendHandle]
	if params.Host == nil {
		selected, err := SelectBackend(backends, params.Plexer, settings)
		if err != nil {
			return plexerRequested{}, err
		}
		backend = selected
	} else {
		held, err := backends.Backend(types.BackendIdHeld)
		if err != nil {
			return plexerRequested{}, err
		}
		backend, err = registry.AgentBackend(context.Background(), held)
		if err != nil {
			return plexerRequested{}, err
		}
	}
	return plexerRequested{Backend: backend, BackendChosen: params.Plexer != nil || settings.Defaults.Backend != nil}, nil
}

// LocalAgentPlan returns the local plan of one agent. Its form was resolved here, so a far agent's
// plan is refused.
func LocalAgentPlan(plan SpawnAgentPlan) (LocalSpawnAgentPlan, error) {
	if plan.Form == nil {
		return LocalSpawnAgentPlan{}, refusal.NewSpawnRefusalError("agent " + plan.Name + " has no form resolved here")
	}
	return LocalSpawnAgentPlan{SpawnAgentPlan: plan, Form: *plan.Form}, nil
}

// WorktreeIntentOf returns a worktree the launch asked for, with orchd's worktree settings.
func WorktreeIntentOf(requested *orchd.SpawnWorktree, settings types.OrchSettings) *worktrees.WorktreeIntent {
	if requested == nil {
		return nil
	}
	return &worktrees.WorktreeIntent{Provider: types.WorktreeProviderId(requested.Provider), Config: settings.Worktrees}
}

// PlanSpawn returns the settings a spawn runs on. On another host the agents run with no pane: the
// backend that places nothing. A nil chosen takes the requested backend.
func PlanSpawn(backends *registry.Registry, params wire.SpawnParams, settings types.OrchSettings, maySpawn bool, chosen types.Backend[types.BackendHandle], packageRoot string, db *store.Store, book *presence.Book) (SpawnSettings, error) {
	requested, err := PlexerRequest(backends, params, settings)
	if err != nil {
		return SpawnSettings{}, err
	}
	backend := chosen
	if backend == nil {
		backend = requested.Backend
	}
	agents := make([]SpawnAgentPlan, 0, len(params.Agents))
	for _, agent := range params.Agents {
		var requestedForm *types.FormId
		if params.Form != nil {
			form := types.FormId(*params.Form)
			requestedForm = &form
		}
		plan := SpawnAgentPlan{
			RequestedForm: requestedForm, Name: agent.Name, Adapter: types.AdapterId(agent.Harness), Model: agent.Model,
			Thinking: types.ThinkingLevel(agent.Thinking), Prompt: agent.Prompt, Backend: backend, ReadOnly: agent.ReadOnly,
		}
		// A far agent's launch is built on its host, which refuses what it cannot run.
		if params.Host != nil {
			plan.Form = nil
			agents = append(agents, plan)
			continue
		}
		adapter, err := admission.ResolveAdapterOrDie(string(agent.Harness), packageRoot, db, book)
		if err != nil {
			return SpawnSettings{}, err
		}
		// Refused here, before anything is made, as its launch would refuse it.
		if err := launch.RequireReadOnlyAble(adapter, agent.Name, agent.ReadOnly, refusal.NewSpawnRefusalError, packageRoot, db, book); err != nil {
			return SpawnSettings{}, err
		}
		held, err := backends.Backend(types.BackendIdHeld)
		if err != nil {
			return SpawnSettings{}, err
		}
		heldBackend, err := registry.AgentBackend(context.Background(), held)
		if err != nil {
			return SpawnSettings{}, err
		}
		selected, err := SelectSpawnForm(requestedForm, settings.Defaults.Forms, adapter, backend, heldBackend)
		if err != nil {
			return SpawnSettings{}, err
		}
		form := selected.Form
		plan.Form = &form
		plan.Backend = selected.Backend
		agents = append(agents, plan)
	}
	if len(agents) == 0 {
		return SpawnSettings{}, refusal.NewSpawnRefusalError("spawn requires at least one agent")
	}
	var host *types.SpawnHost
	var worktree *worktrees.WorktreeIntent
	if params.Host != nil {
		host = &types.SpawnHost{Name: *params.Host}
	} else {
		worktree = WorktreeIntentOf(params.Worktree, settings)
	}
	var lane *types.Lane
	if params.Lane != nil {
		value := types.Lane(*params.Lane)
		lane = &value
	}
	return SpawnSettings{
		Backend:       string(backend.ID()),
		Tab:           params.Tab,
		BackendChosen: requested.BackendChosen,
		Cwd:           params.Cwd,
		Space:         params.Space,
		Host:          host,
		Prefix:        agents[0].Name,
		Agents:        agents,
		Worktree:      worktree,
		Lane:          lane,
		Worker:        !maySpawn,
		Fleet:         settings.Fleet,
		Tiling:        settings.Tiling,
	}, nil
}

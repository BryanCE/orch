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
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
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

// SelectBackend returns the plexer a launch names, else the configured one, else the first that can take an agent.
func SelectBackend(ctx context.Context, backends *registry.Registry, explicit string, settings types.OrchSettings) (types.Backend[types.BackendHandle], error) {
	var configured orchd.Optional[string]
	if settings.Defaults.Backend.Set {
		configured = orchd.Some(string(settings.Defaults.Backend.Value))
	}
	backend, err := backends.ResolveBackend(ctx, registry.ResolveBackendOptions{Explicit: explicit, Configured: configured})
	if err != nil {
		return nil, refusal.NewSpawnRefusalError(err.Error())
	}
	return registry.AgentBackend(ctx, backend)
}

// selectedForm is the form a launch runs and the backend that holds it.
type selectedForm struct {
	Form    types.FormId
	Backend types.Backend[types.BackendHandle]
}

// SelectSpawnForm matches an agent's selected form to the stdio a backend offers.
func SelectSpawnForm(requested orchd.Optional[types.FormId], defaults map[types.AdapterId]types.FormId, adapter types.AgentAdapter, backend, held types.Backend[types.BackendHandle]) (selectedForm, error) {
	var selected orchd.Optional[types.FormId]
	switch {
	case requested.Set:
		selected = requested
	default:
		if form, ok := defaults[adapter.Id]; ok {
			selected = orchd.Some(form)
		} else if adapter.PreferredForm.Set {
			selected = adapter.PreferredForm
		}
	}
	if !selected.Set {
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
	if !supported[selected.Value] {
		return selectedForm{}, refusal.NewSpawnRefusalError("harness " + string(adapter.Id) + " has no " + string(selected.Value) + " form")
	}
	if types.OffersForm(backend.Offers(), selected.Value) {
		return selectedForm{Form: selected.Value, Backend: backend}, nil
	}
	if types.OffersForm(held.Offers(), selected.Value) {
		return selectedForm{Form: selected.Value, Backend: held}, nil
	}
	return selectedForm{}, refusal.NewSpawnRefusalError("no backend here runs the " + string(selected.Value) + " form")
}

// plexerRequested is the plexer a spawn asks for, and whether the human chose it.
type plexerRequested struct {
	Backend       types.Backend[types.BackendHandle]
	BackendChosen bool
}

// PlexerRequest returns the plexer a spawn asks for, and whether the human chose it: the one
// reading both spawn paths share.
func PlexerRequest(ctx context.Context, backends *registry.Registry, params wire.SpawnParams, settings types.OrchSettings) (plexerRequested, error) {
	var backend types.Backend[types.BackendHandle]
	if !params.Host.Set {
		selected, err := SelectBackend(ctx, backends, params.Plexer.Value, settings)
		if err != nil {
			return plexerRequested{}, err
		}
		backend = selected
	} else {
		held, err := backends.Backend(types.BackendIdHeld)
		if err != nil {
			return plexerRequested{}, err
		}
		backend, err = registry.AgentBackend(ctx, held)
		if err != nil {
			return plexerRequested{}, err
		}
	}
	return plexerRequested{Backend: backend, BackendChosen: params.Plexer.Set || settings.Defaults.Backend.Set}, nil
}

// LocalAgentPlan returns the local plan of one agent. Its form was resolved here, so a far agent's
// plan is refused.
func LocalAgentPlan(plan SpawnAgentPlan) (LocalSpawnAgentPlan, error) {
	if !plan.Form.Set {
		return LocalSpawnAgentPlan{}, refusal.NewSpawnRefusalError("agent " + plan.Name + " has no form resolved here")
	}
	return LocalSpawnAgentPlan{SpawnAgentPlan: plan, Form: plan.Form.Value}, nil
}

// WorktreeIntentOf returns a worktree the launch asked for, with orchd's worktree settings.
func WorktreeIntentOf(requested *orchd.SpawnWorktree, settings types.OrchSettings) *worktrees.WorktreeIntent {
	if requested == nil {
		return nil
	}
	return &worktrees.WorktreeIntent{Provider: requested.Provider, Config: settings.Worktrees}
}

// PlanSpawn returns the settings a spawn runs on. On another host the agents run with no pane: the
// backend that places nothing. A nil chosen takes the requested backend.
func PlanSpawn(ctx context.Context, backends *registry.Registry, params wire.SpawnParams, settings types.OrchSettings, maySpawn bool, chosen types.Backend[types.BackendHandle], packageRoot string, book *presence.Book) (SpawnSettings, error) {
	requested, err := PlexerRequest(ctx, backends, params, settings)
	if err != nil {
		return SpawnSettings{}, err
	}
	backend := chosen
	if backend == nil {
		backend = requested.Backend
	}
	agents, err := planSpawnAgents(ctx, backends, params, settings, backend, packageRoot, book)
	if err != nil {
		return SpawnSettings{}, err
	}
	if len(agents) == 0 {
		return SpawnSettings{}, refusal.NewSpawnRefusalError("spawn requires at least one agent")
	}
	var host *types.SpawnHost
	var worktree *worktrees.WorktreeIntent
	if params.Host.Set {
		host = &types.SpawnHost{Name: params.Host.Value}
	} else {
		worktree = WorktreeIntentOf(params.Worktree, settings)
	}
	var lane orchd.Optional[types.Lane]
	if params.Lane.Set {
		lane = orchd.Some(types.Lane(params.Lane.Value))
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

// planSpawnAgents plans each agent a spawn launches, on the backend the spawn runs on.
func planSpawnAgents(ctx context.Context, backends *registry.Registry, params wire.SpawnParams, settings types.OrchSettings, backend types.Backend[types.BackendHandle], packageRoot string, book *presence.Book) ([]SpawnAgentPlan, error) {
	agents := make([]SpawnAgentPlan, 0, len(params.Agents))
	for _, agent := range params.Agents {
		plan, err := planSpawnAgent(ctx, backends, params, settings, backend, packageRoot, book, agent)
		if err != nil {
			return nil, err
		}
		agents = append(agents, plan)
	}
	return agents, nil
}

// planSpawnAgent plans one agent a spawn launches: its form and backend when it runs here, and nothing
// more when it runs on a linked host.
func planSpawnAgent(ctx context.Context, backends *registry.Registry, params wire.SpawnParams, settings types.OrchSettings, backend types.Backend[types.BackendHandle], packageRoot string, book *presence.Book, agent orchd.SpawnAgent) (SpawnAgentPlan, error) {
	var requestedForm orchd.Optional[types.FormId]
	if params.Form.Set {
		requestedForm = orchd.Some(types.FormId(params.Form.Value))
	}
	plan := SpawnAgentPlan{
		RequestedForm: requestedForm, Name: agent.Name, Adapter: types.AdapterId(agent.Harness), Model: agent.Model,
		Thinking: types.ThinkingLevel(agent.Thinking), Prompt: agent.Prompt, Backend: backend, ReadOnly: agent.ReadOnly,
	}
	// A far agent's launch is built on its host, which refuses what it cannot run.
	if params.Host.Set {
		plan.Form = orchd.Optional[orchd.FormId]{}
		return plan, nil
	}
	adapter, err := admission.ResolveAdapterOrDie(agent.Harness, packageRoot, book)
	if err != nil {
		return SpawnAgentPlan{}, err
	}
	// Refused here, before anything is made, as its launch would refuse it.
	if err := launch.RequireReadOnlyAble(adapter, agent.Name, agent.ReadOnly, refusal.NewSpawnRefusalError, packageRoot, book); err != nil {
		return SpawnAgentPlan{}, err
	}
	selected, err := selectAgentForm(ctx, backends, requestedForm, settings, adapter, backend)
	if err != nil {
		return SpawnAgentPlan{}, err
	}
	plan.Form = orchd.Some(selected.Form)
	plan.Backend = selected.Backend
	return plan, nil
}

// selectAgentForm picks the form an agent runs and the backend that holds it, matched against the held backend.
func selectAgentForm(ctx context.Context, backends *registry.Registry, requested orchd.Optional[types.FormId], settings types.OrchSettings, adapter types.AgentAdapter, backend types.Backend[types.BackendHandle]) (selectedForm, error) {
	held, err := backends.Backend(types.BackendIdHeld)
	if err != nil {
		return selectedForm{}, err
	}
	heldBackend, err := registry.AgentBackend(ctx, held)
	if err != nil {
		return selectedForm{}, err
	}
	return SelectSpawnForm(requested, settings.Defaults.Forms, adapter, backend, heldBackend)
}

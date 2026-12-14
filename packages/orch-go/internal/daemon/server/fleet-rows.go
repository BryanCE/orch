package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// provenance is where an agent came from: who spawned it, and the worktree, branch and directory it runs in.
type provenance struct {
	spawnedBy *string
	worktree  *string
	branch    *string
	cwd       *string
}

// agentTuning is the model and thinking level an agent was launched on.
type agentTuning = struct {
	Model    *string `json:"model"`
	Thinking *string `json:"thinking"`
}

// LeasePayloadFrom is the lease facts from the composed view, never from presence or ownership files.
func LeasePayloadFrom(key string, facts shared.LeaseFacts) (types.LeaseStatusPayload, error) {
	// An agent key IS its minted id (A1); a key that is not one names no agent and
	// stays unknown rather than being guessed at.
	view, err := facts.ViewOf(key)
	if err != nil {
		return types.LeaseStatusPayload{}, err
	}
	if view == nil {
		return types.LeaseStatusPayload{Lease: nil, LeaseKnown: false}, nil
	}
	lease := view.HeldBy
	if lease == nil {
		return types.LeaseStatusPayload{Lease: nil, LeaseKnown: true}, nil
	}
	alive, err := facts.HolderAlive(lease.OrchId)
	if err != nil {
		return types.LeaseStatusPayload{}, err
	}
	return types.LeaseStatusPayload{Lease: &types.LeasePayload{HolderId: lease.OrchId, HolderAlive: alive}, LeaseKnown: true}, nil
}

// formatModel is the model as a `provider/model` spec carrying its thinking level.
func formatModel(provider *string, model string, thinking *string) string {
	prefix := ""
	if provider != nil {
		prefix = *provider
	}
	return policy.ModelSpec(prefix+"/"+model, thinking)
}

// presenceModelString is the model the agent reports it runs, or nil when it reports none.
func presenceModelString(pres *orchd.PresenceEntry) *string {
	if pres == nil || pres.Status == nil || pres.Status.ModelId == nil || *pres.Status.ModelId == "" {
		return nil
	}
	model := formatModel(pres.Status.ModelProvider, *pres.Status.ModelId, pres.Status.Thinking)
	return &model
}

// sessionModelString is the model the agent's session shows, or nil when it shows none.
func sessionModelString(sview *orchd.SessionView) *string {
	if sview == nil || sview.Model == nil || *sview.Model == "" {
		return nil
	}
	model := formatModel(sview.Provider, *sview.Model, sview.Thinking)
	return &model
}

// deriveModelString is what the agent reports it runs, else what its session shows, else the model
// orch launched it on.
func deriveModelString(pres *orchd.PresenceEntry, sview *orchd.SessionView, adapter *types.AgentAdapter, launched *agentTuning) string {
	if presenceModel := presenceModelString(pres); presenceModel != nil && *presenceModel != "" {
		return *presenceModel
	}
	if sessionModel := sessionModelString(sview); sessionModel != nil && *sessionModel != "" {
		return *sessionModel
	}
	if launched != nil && launched.Model != nil && *launched.Model != "" {
		return policy.ModelSpec(*launched.Model, launched.Thinking)
	}
	if adapter != nil && adapter.DefaultModel != nil {
		if adapterDefault := adapter.DefaultModel.DefaultModelString(); adapterDefault != nil && *adapterDefault != "" {
			return *adapterDefault + " (default)"
		}
	}
	return "-"
}

// derivedState is the state a row shows, whether it fell back to the entity or the session, and whether the agent exited.
type derivedState struct {
	state         string
	stateFallback bool
	exited        bool
}

// deriveState is the state a row shows for an agent.
func deriveState(pres *orchd.PresenceEntry, ent orchd.Entity, sview *orchd.SessionView, hostOffline bool) derivedState {
	if pres == nil || pres.Status == nil {
		switch {
		case ent.BackendStatus != nil:
			return derivedState{state: *ent.BackendStatus, stateFallback: true}
		case sview != nil && sview.State != nil:
			return derivedState{state: string(*sview.State), stateFallback: true}
		case sview != nil:
			return derivedState{state: "idle", stateFallback: true}
		default:
			return derivedState{state: "unknown", stateFallback: true}
		}
	}
	if pres.Liveness == "dead" {
		return derivedState{state: "exited", exited: true}
	}
	// Its host cannot be asked now: what that host last reported stands, and the row says the
	// host is offline. Any other unknown, as while its program is swapped, reads unknown.
	if pres.Liveness == "unknown" {
		if hostOffline {
			return derivedState{state: pres.Status.State}
		}
		return derivedState{state: "unknown"}
	}
	return derivedState{state: pres.Status.State}
}

// deriveCost is what the run has spent: what the agent reports, else what its session shows, else nothing.
func deriveCost(pres *orchd.PresenceEntry, sview *orchd.SessionView) float64 {
	if pres != nil && pres.Status != nil && pres.Status.Cost != nil {
		return *pres.Status.Cost
	}
	if sview != nil && sview.Cost != nil {
		return *sview.Cost
	}
	return 0
}

// deriveContextPercent is how full the agent's context window is, or nil when unknown.
func deriveContextPercent(pres *orchd.PresenceEntry) *float64 {
	if pres == nil || pres.Status == nil {
		return nil
	}
	return pres.Status.ContextPercent
}

// presenceTokens is the token counts the agent reports, or nil when it reports none.
func presenceTokens(pres *orchd.PresenceEntry) *orchd.TokenTotals {
	if pres == nil || pres.Status == nil {
		return nil
	}
	status := pres.Status
	if status.TokensIn == nil && status.TokensOut == nil && status.CacheRead == nil && status.CacheWrite == nil {
		return nil
	}
	return &orchd.TokenTotals{Input: status.TokensIn, Output: status.TokensOut, CacheRead: status.CacheRead, CacheWrite: status.CacheWrite}
}

// sessionViewFor is the harness's own session file, read only for an agent whose bridge never reported.
func sessionViewFor(ent orchd.Entity, adapter *types.AgentAdapter) *orchd.SessionView {
	if adapter == nil || adapter.SessionView == nil || ent.SessionPath == nil || *ent.SessionPath == "" {
		return nil
	}
	return adapter.SessionView.ReadSessionView(types.SessionViewInput{SessionPath: ent.SessionPath})
}

// deriveViewTask is the task a row shows: the question a waiting agent asks, else the task it reports, else its session's.
func deriveViewTask(pres *orchd.PresenceEntry, sview *orchd.SessionView, questionOf func(agentID string) (*string, error), agentID string) (string, error) {
	var status *orchd.AgentStatusRow
	if pres != nil {
		status = pres.Status
	}
	var question *string
	if status != nil && status.State == "asking" {
		asked, err := questionOf(agentID)
		if err != nil {
			return "", err
		}
		if asked != nil {
			question = asked
		} else {
			question = status.BlockedMessage
		}
	}
	var asking *string
	if question != nil && *question != "" {
		line := "Q: " + *question
		asking = &line
	}
	var task, sessionTask *string
	if status != nil {
		task = status.Task
	}
	if sview != nil {
		sessionTask = sview.Task
	}
	return text.FirstNonEmptyText(asking, task, sessionTask), nil
}

// deriveViewLast is the last text a row shows: what the agent reports, else its result, else its session's.
func deriveViewLast(pres *orchd.PresenceEntry, sview *orchd.SessionView) string {
	var lastText, result, sessionText *string
	if pres != nil {
		result = pres.Result
		if pres.Status != nil {
			lastText = pres.Status.LastText
		}
	}
	if sview != nil {
		sessionText = sview.LastText
	}
	return text.FirstNonEmptyText(lastText, result, sessionText)
}

// viewProvenance is where the agent of a view came from; nil facts for no view.
func viewProvenance(view *orchd.AgentView) provenance {
	if view == nil {
		return provenance{}
	}
	cwd := view.Environment.Cwd
	return provenance{spawnedBy: view.SpawnedBy, worktree: view.Environment.Worktree, branch: view.Environment.Branch, cwd: &cwd}
}

// FleetNames resolves every id a row points at to its display name once.
func FleetNames(rows []orchd.StatusRow, views map[string]orchd.AgentView, spaces map[string]string) types.FleetNames {
	agents := map[string]string{}
	spaceNames := map[string]string{}
	nameAgent := func(id *string) {
		if id == nil || *id == "" {
			return
		}
		if _, named := agents[*id]; named {
			return
		}
		if view, ok := views[*id]; ok && view.Name != "" {
			agents[*id] = view.Name
		}
	}
	for _, row := range rows {
		nameAgent(row.SpawnedBy)
		nameAgent(row.RootAgentId.Ptr())
		if row.Lease != nil {
			holder := row.Lease.HolderId
			nameAgent(&holder)
		}
		space := row.SpaceId
		if space.Ptr() == nil || *space.Ptr() == "" {
			continue
		}
		if _, named := spaceNames[*space.Ptr()]; named {
			continue
		}
		if name := shared.SpaceName(space.Ptr(), spaces); name != nil && *name != "" {
			spaceNames[*space.Ptr()] = *name
		}
	}
	return types.FleetNames{Agents: agents, Spaces: spaceNames}
}

// RowProcess is the stored process an agent row runs as, and whether its host is another machine
// whose link is down.
type RowProcess struct {
	// Pid is nil for an agent another host runs: its pid is that host's.
	Pid     *int64
	Offline *types.HostOffline
}

// storedFacts is what orch stored when it made the row: its kind, its creation instant, and the
// process it runs as.
func storedFacts(row *orchd.StatusRow, agent *orchd.AgentView, process *RowProcess) {
	if agent != nil {
		kind := agent.Kind
		createdAt := agent.CreatedAt
		row.Kind = &kind
		row.CreatedAt = &createdAt
	}
	if process == nil {
		return
	}
	if process.Pid != nil {
		pid := float64(*process.Pid)
		row.Pid = &pid
	}
	if process.Offline != nil {
		offline := &struct {
			// LastSeen When the host was last seen, as a Unix time in milliseconds, or null when never.
			LastSeen *float64 `json:"lastSeen"`
		}{}
		if process.Offline.LastSeen != nil {
			lastSeen := float64(*process.Offline.LastSeen)
			offline.LastSeen = &lastSeen
		}
		row.HostOffline = offline
	}
}

// StatusRowFromEntity builds the status row of one entity from the composed views, the lease facts
// and what the store holds about its question and process. The caller is the agent asking, or nil
// when it is not one. askedByOf names the host that asked this orchd to run an agent, or nil when
// it was asked for here.
func StatusRowFromEntity(
	ctx context.Context,
	db *store.Store,
	packageRoot string,
	entity orchd.Entity,
	views map[string]orchd.AgentView,
	leaseFacts shared.LeaseFacts,
	questionOf func(agentID string) (*string, error),
	processOf func(agentID string) (*RowProcess, error),
	askedByOf func(agentID string) *string,
	caller *string,
) (orchd.StatusRow, error) {
	agentView := shared.ViewForKey(views, entity.Key)
	process, err := processOf(entity.Key)
	if err != nil {
		return orchd.StatusRow{}, err
	}
	owned := entity.Managed
	if caller != nil {
		owned, err = authority.OwnsAgent(ctx, db, *caller, entity.Key)
		if err != nil {
			return orchd.StatusRow{}, err
		}
	}
	lease, err := LeasePayloadFrom(entity.Key, leaseFacts)
	if err != nil {
		return orchd.StatusRow{}, err
	}
	key := entity.Key
	row := orchd.StatusRow{
		Key:           key,
		AgentId:       orchd.PatchSet(key),
		PaneId:        entity.PaneId,
		Managed:       entity.Managed,
		Owned:         owned,
		Host:          entity.Host,
		Tab:           entity.TabLabel,
		Agent:         entity.Agent,
		LeaseKnown:    lease.LeaseKnown,
		Focused:       entity.Focused,
		Backend:       entity.Backend,
		BackendStatus: entity.BackendStatus,
		SpaceId:       orchd.PatchSetOrKeep(entity.Space),
		AskedBy:       askedByOf(key),
	}
	if lease.Lease != nil {
		row.Lease = &struct {
			// HolderAlive Whether that holder is still alive.
			HolderAlive bool `json:"holderAlive"`

			// HolderId The id of the holder that leases the agent.
			HolderId string `json:"holderId"`
		}{HolderAlive: lease.Lease.HolderAlive, HolderId: lease.Lease.HolderId}
	}
	if agentView != nil {
		rootAgentID := agentView.RootAgentId
		row.RootAgentId = orchd.PatchSet(rootAgentID)
		name := agentView.Name
		row.Name = &name
		row.Form = agentView.Form
		if agentView.Environment.Space != nil {
			row.SpaceId = orchd.PatchSetOrKeep(agentView.Environment.Space)
		}
	} else if entity.Managed {
		row.Name = entity.Name
	}
	storedFacts(&row, agentView, process)
	origin := viewProvenance(agentView)
	row.SpawnedBy = origin.spawnedBy
	row.Worktree = origin.worktree
	row.Branch = origin.branch
	row.Cwd = origin.cwd
	hostOffline := process != nil && process.Offline != nil
	if err := liveFacts(&row, db, packageRoot, entity, agentView, questionOf, hostOffline); err != nil {
		return orchd.StatusRow{}, err
	}
	return row, nil
}

// liveFacts sets what the agent's presence says now, or its session when it has reported nothing.
func liveFacts(row *orchd.StatusRow, db *store.Store, packageRoot string, entity orchd.Entity, agentView *orchd.AgentView, questionOf func(agentID string) (*string, error), hostOffline bool) error {
	pres := entity.Presence
	harness := ""
	if agentView != nil {
		harness = agentView.HarnessId
	} else if entity.Agent != nil {
		harness = *entity.Agent
	}
	adapter, _ := adapters.GetAdapter(types.AdapterId(harness), packageRoot, db)
	var sview *orchd.SessionView
	if pres == nil || pres.Status == nil {
		sview = sessionViewFor(entity, adapter)
	}
	derived := deriveState(pres, entity, sview, hostOffline)
	alive := types.NotDead(pres)
	var launched *agentTuning
	if agentView != nil {
		tuning := agentTuning(agentView.Tuning)
		launched = &tuning
	}
	task, err := deriveViewTask(pres, sview, questionOf, entity.Key)
	if err != nil {
		return err
	}
	collapsedTask := util.Collapse(task)
	collapsedLast := util.Collapse(deriveViewLast(pres, sview))
	row.Model = deriveModelString(pres, sview, adapter, launched)
	row.State = agentstate.DisplayStatusState(orchd.StatusRow{State: derived.state, Alive: alive, Exited: derived.exited})
	row.StateFallback = derived.stateFallback
	row.Exited = derived.exited
	row.Alive = alive
	row.Task = &collapsedTask
	row.LastText = &collapsedLast
	// An ended agent's last reported error is why it ended.
	if derived.exited || !alive {
		if pres != nil && pres.Status != nil {
			row.EndReason = pres.Status.LastError
		}
	}
	// What the run has spent, and which dispatch it is.
	row.Cost = deriveCost(pres, sview)
	row.CtxPercent = deriveContextPercent(pres)
	if pres != nil && pres.Status != nil {
		row.DispatchId = pres.Status.DispatchId
	}
	row.Tokens = presenceTokens(pres)
	if row.Tokens == nil && sview != nil {
		row.Tokens = sview.Tokens
	}
	return nil
}

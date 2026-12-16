package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// chromeOutcome is what a rename did to the pane showing the agent, apart from the name orch records.
type chromeOutcome struct {
	Chrome      orchd.ChromeState      `json:"chrome"`
	ChromeError orchd.Optional[string] `json:"chromeError"`
}

// adoptedAgent is one result of an adopt.
type adoptedAgent = orchd.AdoptedAgent

// liveRecordedProcess reports whether the process recorded for an agent is alive, wherever it runs.
func liveRecordedProcess(ctx context.Context, liveness *processplace.Liveness, db *store.Store, agentID types.AgentId) (bool, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	return liveness.AgentIsLive(ctx, agentID, linked)
}

// actorOrDie is the orch a lease verb acts as. A caller with no registered identity holds nothing.
func actorOrDie(actor string) (string, error) {
	if actor == "" {
		return "", errors.New("orch has no row for this caller; run orch whoami to register it.")
	}
	return actor, nil
}

// resolveTarget resolves a target to an agent: C4d - resolving a target to an id is ONE operation at the
// boundary, never a lookup re-spelled per command. C4c - names carry no uniqueness: an id always wins, a
// unique name resolves, and several matches is a lookup that found more than one agent and asks which id
// was meant.
func resolveTarget(ctx context.Context, db *store.Store, target string) (types.AgentRow, error) {
	exact, err := db.AgentByID(ctx, types.AgentId(target))
	if err != nil {
		return types.AgentRow{}, err
	}
	if exact != nil {
		return *exact, nil
	}
	ids, err := db.AgentIDsByName(ctx, target)
	if err != nil {
		return types.AgentRow{}, err
	}
	if len(ids) > 1 {
		return types.AgentRow{}, fmt.Errorf("Ambiguous target \"%s\": %d agents share that name (%s). Which id did you mean?", target, len(ids), strings.Join(ids, ", "))
	}
	if len(ids) == 1 {
		row, err := db.AgentByID(ctx, types.AgentId(ids[0]))
		if err != nil {
			return types.AgentRow{}, err
		}
		if row != nil {
			return *row, nil
		}
	}
	return types.AgentRow{}, fmt.Errorf("No agent matches \"%s\".", target)
}

func displayName(row types.AgentRow) string {
	if row.Name != "" {
		return row.Name
	}
	return string(row.ID)
}

func liveDescendants(ctx context.Context, db *store.Store, parentID types.AgentId, result []types.AgentRow) ([]types.AgentRow, error) {
	children, err := db.ChildrenOf(ctx, string(parentID))
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		if child.Ending == nil {
			result = append(result, child)
		}
		result, err = liveDescendants(ctx, db, child.ID, result)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func allDescendants(ctx context.Context, db *store.Store, parentID types.AgentId, result []types.AgentRow) ([]types.AgentRow, error) {
	children, err := db.ChildrenOf(ctx, string(parentID))
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		result = append(result, child)
		result, err = allDescendants(ctx, db, child.ID, result)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// assertNotHeldByLiveForeignOrch is C3 - the one place that answers "may this orch drive that agent?".
// Mutual exclusion, never authorization: only a LIVE foreign holder excludes, and only a deliberate
// --steal takes an agent from one.
func assertNotHeldByLiveForeignOrch(ctx context.Context, liveness *processplace.Liveness, db *store.Store, row types.AgentRow, holderID types.OrchId, orchID types.OrchId, opts types.LeaseOptions) error {
	if orchID != "" && holderID == orchID {
		return nil
	}
	if opts.Steal.Set && opts.Steal.Value {
		return nil
	}
	live, err := liveRecordedProcess(ctx, liveness, db, types.AgentId(holderID))
	if err != nil {
		return err
	}
	if !live {
		return nil
	}
	return fmt.Errorf("%s is leased by live orch %s.", displayName(row), holderID)
}

// detachAgent releases the caller's lease, or expires a stale one. An already-unleased agent is a
// friendly no-op.
//
// Rule 11: a lease is mutual exclusion, and only a LIVE holder excludes anyone. A dead holder's lease is
// a stale row, and refusing to release it strands the agent permanently - every driving verb is gated on
// that same lease, so detach is the only way out and must never be blocked by the thing it exists to
// clear. C4: taking it from a LIVE orch is deliberate, and that is what --steal is.
func detachAgent(ctx context.Context, liveness *processplace.Liveness, db *store.Store, target string, orchID types.OrchId, opts types.LeaseOptions) (wire.DetachResult, error) {
	now := opts.Now
	row, err := resolveTarget(ctx, db, target)
	if err != nil {
		return wire.DetachResult{}, err
	}
	lease, err := db.CurrentLease(ctx, row.ID)
	if err != nil {
		return wire.DetachResult{}, err
	}
	if lease == nil {
		return wire.DetachResult{Id: string(row.ID), Name: displayName(row), Released: false}, nil
	}
	if lease.OrchID != orchID {
		if err := assertNotHeldByLiveForeignOrch(ctx, liveness, db, row, lease.OrchID, orchID, opts); err != nil {
			return wire.DetachResult{}, err
		}
		// Closed as "expired", not "released": no caller held it to release.
		if err := db.ExpireLease(ctx, row.ID, now); err != nil {
			return wire.DetachResult{}, err
		}
		return wire.DetachResult{Id: string(row.ID), Name: displayName(row), Released: true}, nil
	}
	if err := db.ReleaseLease(ctx, row.ID, orchID, now, nil); err != nil {
		return wire.DetachResult{}, err
	}
	return wire.DetachResult{Id: string(row.ID), Name: displayName(row), Released: true}, nil
}

// adoptAgent adopts an unleased agent, one whose holder is no longer alive, or - with --steal - one a
// live orch still holds. C5: this writes lease rows and nothing else, so the agent is not reset, not
// re-attached, and loses no context.
func adoptAgent(ctx context.Context, liveness *processplace.Liveness, db *store.Store, target string, orchID types.OrchId, opts types.LeaseOptions) (adoptedAgent, error) {
	now := opts.Now
	row, err := resolveTarget(ctx, db, target)
	if err != nil {
		return adoptedAgent{}, err
	}
	if row.Ending != nil {
		return adoptedAgent{}, fmt.Errorf("%s has ended and cannot be adopted.", displayName(row))
	}
	if row.ID == types.AgentId(orchID) {
		return adoptedAgent{}, fmt.Errorf("Cannot adopt the calling orch agent %s.", displayName(row))
	}
	if !row.SpawnedBy.Set {
		return adoptedAgent{}, fmt.Errorf("%s is a root (a terminal or a harness session); orch adopts only spawned agents.", displayName(row))
	}
	lease, err := db.CurrentLease(ctx, row.ID)
	if err != nil {
		return adoptedAgent{}, err
	}
	if lease != nil && lease.OrchID == types.OrchId(orchID) {
		return adoptedAgent{Id: string(row.ID), Name: displayName(row), Adopted: false}, nil
	}
	if lease != nil {
		if err := assertNotHeldByLiveForeignOrch(ctx, liveness, db, row, lease.OrchID, types.OrchId(orchID), opts); err != nil {
			return adoptedAgent{}, err
		}
	}
	if _, err := db.AdoptLease(ctx, row.ID, orchID, now); err != nil {
		return adoptedAgent{}, err
	}
	return adoptedAgent{Id: string(row.ID), Name: displayName(row), Adopted: true}, nil
}

// renameTarget renames an agent in the store. C4f - an agent may rename ITSELF with no lease in force,
// because acting on itself is not driving. Renaming ANOTHER agent is driving, so it meets the same
// live-foreign-holder gate as dispatch/message/model/reset.
func renameTarget(ctx context.Context, liveness *processplace.Liveness, db *store.Store, book *presence.Book, target string, callerID types.AgentId, name string) (orchd.LeaseResult, error) {
	row, err := resolveTarget(ctx, db, target)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	if callerID == "" || row.ID != callerID {
		if err := assertRenameAllowed(ctx, liveness, db, row, callerID); err != nil {
			return orchd.LeaseResult{}, err
		}
	}
	if err := assertNameFreeFor(ctx, db, book, row.ID, name); err != nil {
		return orchd.LeaseResult{}, err
	}
	renamed, err := db.RenameAgent(ctx, row.ID, name)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	if !renamed {
		return orchd.LeaseResult{}, fmt.Errorf("No agent matches \"%s\".", target)
	}
	return orchd.LeaseResult{Id: string(row.ID), Name: name}, nil
}

// assertRenameAllowed refuses renaming another agent whose lease a live foreign orch holds.
func assertRenameAllowed(ctx context.Context, liveness *processplace.Liveness, db *store.Store, row types.AgentRow, callerID types.AgentId) error {
	lease, err := db.CurrentLease(ctx, row.ID)
	if err != nil || lease == nil {
		return err
	}
	return assertNotHeldByLiveForeignOrch(ctx, liveness, db, row, lease.OrchID, types.OrchId(callerID), types.LeaseOptions{})
}

// assertNameFreeFor refuses a name a live agent in the same space as agentID holds.
func assertNameFreeFor(ctx context.Context, db *store.Store, book *presence.Book, agentID types.AgentId, name string) error {
	views, err := db.AgentViews(ctx)
	if err != nil {
		return err
	}
	open := map[string]orchd.AgentView{}
	for _, view := range views {
		if !view.EndedAt.Set {
			open[view.Id] = view
		}
	}
	entries, err := book.LoadPresence(ctx)
	if err != nil {
		return err
	}
	held := make(map[string]*orchd.PresenceEntry, len(entries))
	for key, entry := range entries {
		entry := entry
		held[key] = &entry
	}
	view, err := db.AgentView(ctx, agentID)
	if err != nil {
		return err
	}
	var space orchd.Optional[string]
	if view != nil {
		space = view.Environment.Space
	}
	return policy.AssertNameFree(open, held, name, space)
}

// reapAgent deletes an agent subtree after proving no live descendant or process remains.
func reapAgent(ctx context.Context, liveness *processplace.Liveness, db *store.Store, prompts *control.Prompts, target string) (orchd.LeaseResult, error) {
	row, err := resolveTarget(ctx, db, target)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	live, err := liveRecordedProcess(ctx, liveness, db, row.ID)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	return reapResolved(ctx, db, prompts, row, !live)
}

// reapResolved deletes a resolved agent's subtree. `processEnded` is whether its own process is proven
// gone: by this host, or by the host it ran on, which reaped it there first.
func reapResolved(ctx context.Context, db *store.Store, prompts *control.Prompts, row types.AgentRow, processEnded bool) (orchd.LeaseResult, error) {
	descendants, err := allDescendants(ctx, db, row.ID, []types.AgentRow{})
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	live, err := liveDescendants(ctx, db, row.ID, []types.AgentRow{})
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	if len(live) > 0 {
		names := make([]string, 0, len(live))
		for _, child := range live {
			names = append(names, fmt.Sprintf("%s (%s)", displayName(child), child.ID))
		}
		return orchd.LeaseResult{}, fmt.Errorf("Cannot reap %s: live descendants: %s.", displayName(row), strings.Join(names, ", "))
	}
	if !processEnded {
		return orchd.LeaseResult{}, fmt.Errorf("Cannot reap %s: process is still running; close first.", displayName(row))
	}
	// Foreign leases never gate ending/reaping. Delete descendants first because
	// agents.spawned_by intentionally has no ON DELETE CASCADE. JSONL history stays.
	for index := len(descendants) - 1; index >= 0; index-- {
		if err := presence.ReapAgentRecord(ctx, db, prompts, descendants[index].ID); err != nil {
			return orchd.LeaseResult{}, err
		}
	}
	if err := presence.ReapAgentRecord(ctx, db, prompts, row.ID); err != nil {
		return orchd.LeaseResult{}, err
	}
	return orchd.LeaseResult{Id: string(row.ID), Name: displayName(row)}, nil
}

// reapCandidates classifies a candidate without reading the store or inspecting processes.
func reapCandidates(rows []orchd.ReapCandidate) ([]orchd.ReapCandidate, error) {
	candidates := make([]orchd.ReapCandidate, 0, len(rows))
	for _, row := range rows {
		classification := orchd.ReapCandidateClassificationDead
		if row.ProcessLive {
			classification = orchd.ReapCandidateClassificationIdle
		}
		kind, err := row.Ownership.Kind()
		if err != nil {
			return nil, fmt.Errorf("unknown reap ownership: %w", err)
		}
		switch kind {
		case orchd.ReapOwnershipKindLeased:
			if _, err := row.Ownership.AsReapOwnershipLeased(); err != nil {
				return nil, fmt.Errorf("unknown reap ownership: %w", err)
			}
			classification = orchd.ReapCandidateClassificationHeld
		case orchd.ReapOwnershipKindUnleased:
			if _, err := row.Ownership.AsReapOwnershipUnleased(); err != nil {
				return nil, fmt.Errorf("unknown reap ownership: %w", err)
			}
		}
		row.Classification = classification
		candidates = append(candidates, row)
	}
	return candidates, nil
}

func reapOwnership(ctx context.Context, liveness *processplace.Liveness, directory types.OrchDir, db *store.Store, agentID, callerID types.AgentId) (orchd.ReapOwnership, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return orchd.ReapOwnership{}, err
	}
	drive := agent.DeriveDriveState(ctx, liveness, agentID, types.DriveStateOptions{Directory: orchd.Some(directory), CurrentOrchID: orchd.Some(string(callerID))}, db, linked)
	switch drive.Kind {
	case orchd.DriveStateKindLeased:
		var ownership orchd.ReapOwnership
		if err := ownership.FromReapOwnershipLeased(orchd.ReapOwnershipLeased{Holder: drive.Owner, Kind: orchd.ReapOwnershipLeasedKindLeased}); err != nil {
			return orchd.ReapOwnership{}, err
		}
		return ownership, nil
	case orchd.DriveStateKindUnleased:
		reason := string(orchd.ReapOwnershipUnleasedReasonNone)
		if drive.Owner == shared.DeadHolderDriver {
			reason = string(orchd.ReapOwnershipUnleasedReasonHolderGone)
		}
		var ownership orchd.ReapOwnership
		if err := ownership.FromReapOwnershipUnleased(orchd.ReapOwnershipUnleased{Kind: orchd.ReapOwnershipUnleasedKindUnleased, Reason: orchd.ReapOwnershipUnleasedReason(reason)}); err != nil {
			return orchd.ReapOwnership{}, err
		}
		return ownership, nil
	default:
		return orchd.ReapOwnership{}, fmt.Errorf("unknown drive state %s", drive.Kind)
	}
}

func classifiedReapCandidates(ctx context.Context, liveness *processplace.Liveness, directory types.OrchDir, db *store.Store, callerID types.AgentId) ([]orchd.ReapCandidate, error) {
	live, err := db.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	inputs := []orchd.ReapCandidate{}
	for _, row := range live {
		if row.ID == callerID || row.SessionToken.Set {
			continue
		}
		ownership, err := reapOwnership(ctx, liveness, directory, db, row.ID, callerID)
		if err != nil {
			return nil, err
		}
		processLive, err := liveRecordedProcess(ctx, liveness, db, row.ID)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, orchd.ReapCandidate{
			Id:          string(row.ID),
			Name:        displayName(row),
			HarnessId:   string(row.HarnessID),
			CreatedAt:   row.CreatedAt,
			Ownership:   ownership,
			ProcessLive: processLive,
		})
	}
	return reapCandidates(inputs)
}

// Detach releases the caller's lease on a target.
func Detach(ctx context.Context, state *server.DaemonState, params wire.DetachParams) (wire.DetachResult, error) {
	actor, err := actorOrDie(params.Actor)
	if err != nil {
		return wire.DetachResult{}, err
	}
	return detachAgent(ctx, state.Liveness, state.Store.Get(), params.Target, types.OrchId(actor), types.LeaseOptions{Now: state.Clock().UnixMilli(), Steal: params.Steal})
}

// Adopt adopts the named targets. `--all` adopts every orphan. A live holder's agent and a root (a
// terminal, a harness session) stay out: a sweep that took them would be the opposite of deliberate.
func Adopt(ctx context.Context, state *server.DaemonState, params wire.AdoptParams) (wire.AdoptResult, error) {
	orchID, err := actorOrDie(params.Actor)
	if err != nil {
		return wire.AdoptResult{}, err
	}
	var results []adoptedAgent
	if params.All.Set && params.All.Value {
		results, err = adoptAllOrphans(ctx, state, types.AgentId(orchID))
	} else {
		results, err = adoptNamedTargets(ctx, state, params, types.AgentId(orchID))
	}
	if err != nil {
		return wire.AdoptResult{}, err
	}
	return wire.AdoptResult{Results: results}, nil
}

// adoptNamedTargets adopts each agent the request names.
func adoptNamedTargets(ctx context.Context, state *server.DaemonState, params wire.AdoptParams, orchID types.AgentId) ([]adoptedAgent, error) {
	if len(params.Targets) == 0 {
		return nil, errors.New("adopt names its targets or asks for --all")
	}
	results := []adoptedAgent{}
	for _, target := range params.Targets {
		adopted, err := adoptAgent(ctx, state.Liveness, state.Store.Get(), target, types.OrchId(orchID), types.LeaseOptions{Now: state.Clock().UnixMilli(), Steal: params.Steal})
		if err != nil {
			return nil, err
		}
		results = append(results, adopted)
	}
	return results, nil
}

// adoptAllOrphans adopts every live orphan other than the adopting orch itself.
func adoptAllOrphans(ctx context.Context, state *server.DaemonState, orchID types.AgentId) ([]adoptedAgent, error) {
	db := state.Store.Get()
	live, err := db.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	results := []adoptedAgent{}
	for _, row := range live {
		if row.ID == orchID {
			continue
		}
		orphan, err := authority.IsOrphan(ctx, state.Liveness, db, row)
		if err != nil {
			return nil, err
		}
		if !orphan {
			continue
		}
		adopted, err := adoptAgent(ctx, state.Liveness, db, string(row.ID), types.OrchId(orchID), types.LeaseOptions{Now: state.Clock().UnixMilli()})
		if err != nil {
			return nil, err
		}
		results = append(results, adopted)
	}
	return results, nil
}

// Orphans is what `orch adopt` lists before the caller names any: every live orphan.
func Orphans(ctx context.Context, state *server.DaemonState) (wire.OrphansResult, error) {
	orphans, err := authority.OrphanAgents(ctx, state.Liveness, state.Store.Get())
	if err != nil {
		return wire.OrphansResult{}, err
	}
	agents := make([]orchd.Orphan, 0, len(orphans))
	for _, orphan := range orphans {
		agents = append(agents, orchd.Orphan{Id: string(orphan.Id), Name: orphan.Name})
	}
	return wire.OrphansResult{Agents: agents}, nil
}

// Rename writes orch's name first and alone, then the agent's pane shows it where the agent runs; one
// on a linked host is renamed by that host's orchd in its own store and pane. A border that could not
// follow is reported, and never undoes the rename.
func Rename(ctx context.Context, state *server.DaemonState, params wire.RenameParams) (wire.RenameResult, error) {
	renamed, err := renameTarget(ctx, state.Liveness, state.Store.Get(), state.Presence, params.Target, types.AgentId(params.Actor), params.Name)
	if err != nil {
		return wire.RenameResult{}, err
	}
	chrome, err := atAgentHost(ctx, state, renamed.Id, agentHostActs[chromeOutcome]{
		Here: func(ctx context.Context, here types.HereAgent) (chromeOutcome, error) {
			return showName(ctx, state, here, renamed.Name)
		},
		There: driveThere(state, func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveRename(orchd.PeerDriveRename{Action: orchd.PeerDriveRenameActionRename, Key: renamed.Id, Name: renamed.Name, Actor: orchd.NonEmpty(params.Actor)})
		}, orchd.PeerDriveResult.AsRename, func(shown orchd.PeerDriveResultRename) chromeOutcome {
			return chromeOutcome{Chrome: shown.Chrome, ChromeError: shown.ChromeError}
		}),
	})
	if err != nil {
		return wire.RenameResult{}, err
	}
	return wire.RenameResult{Id: renamed.Id, Name: renamed.Name, Chrome: chrome.Chrome, ChromeError: chrome.ChromeError}, nil
}

// renameHere renames an agent this orchd runs, for a rename a linked host's orchd ruled on, and shows it.
func renameHere(ctx context.Context, state *server.DaemonState, here types.HereAgent, name string) (chromeOutcome, error) {
	if err := policy.AssertValidAgentName(name); err != nil {
		return chromeOutcome{}, err
	}
	renamed, err := state.Store.Get().RenameAgent(ctx, here.ID, name)
	if err != nil {
		return chromeOutcome{}, err
	}
	if !renamed {
		return chromeOutcome{}, fmt.Errorf("No agent matches \"%s\".", here.ID)
	}
	return showName(ctx, state, here, name)
}

// showName lets the agent's environment show its new name: the plexer's agent name, then its pane
// border. An environment with neither has nothing to show, which is an answer (E14).
func showName(ctx context.Context, state *server.DaemonState, here types.HereAgent, name string) (chromeOutcome, error) {
	route, err := dispatch.ResolveTargetRoute(ctx, state.Backends, state.Store.Get(), here)
	if err != nil {
		return chromeOutcome{}, err
	}
	if route == nil {
		return chromeOutcome{Chrome: orchd.ChromeStateNone}, nil
	}
	if naming := route.Backend.Roles().AgentNaming; naming != nil && *naming != nil {
		if err := (*naming).RenameAgent(ctx, route.Handle, name); err != nil {
			return chromeFailed(state, here, route, err), nil
		}
	}
	labeling := route.Backend.Roles().Labeling
	if labeling == nil || *labeling == nil {
		return chromeOutcome{Chrome: orchd.ChromeStateNone}, nil
	}
	if err := (*labeling).SetLabel(ctx, route.Handle, name); err != nil {
		return chromeFailed(state, here, route, err), nil
	}
	return chromeOutcome{Chrome: orchd.ChromeStateRenamed}, nil
}

func chromeFailed(state *server.DaemonState, here types.HereAgent, route *dispatch.TargetRoute, cause error) chromeOutcome {
	message := cause.Error()
	state.Services.Logger.ForAgent(here.ID).Warn("rename.chrome-failed", orchlog.Text("handle", fmt.Sprint(route.Handle)), orchlog.Text("error", message))
	return chromeOutcome{Chrome: orchd.ChromeStateFailed, ChromeError: orchd.Some(message)}
}

// ReapCandidateList lists the agents reap would take.
func ReapCandidateList(ctx context.Context, state *server.DaemonState, params wire.ReapCandidatesParams) (wire.ReapCandidatesResult, error) {
	actor, err := actorOrDie(params.Actor)
	if err != nil {
		return wire.ReapCandidatesResult{}, err
	}
	candidates, err := classifiedReapCandidates(ctx, state.Liveness, state.Directory, state.Store.Get(), types.AgentId(actor))
	if err != nil {
		return wire.ReapCandidatesResult{}, err
	}
	return wire.ReapCandidatesResult{Candidates: candidates}, nil
}

// reapAnywhere reaps an agent where it runs. One on a linked host is reaped by that host's orchd first,
// which proves its process gone; then this host drops its own record of it. Never gated by a lease
// (Rule 11).
func reapAnywhere(ctx context.Context, state *server.DaemonState, target string, actor string) (orchd.LeaseResult, error) {
	db := state.Store.Get()
	row, err := resolveTarget(ctx, db, target)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	return atAgentHost(ctx, state, string(row.ID), agentHostActs[orchd.LeaseResult]{
		Here: func(ctx context.Context, _ types.HereAgent) (orchd.LeaseResult, error) {
			return reapAgent(ctx, state.Liveness, db, state.Control, string(row.ID))
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (orchd.LeaseResult, error) {
			request, err := orchd.NewPeerDriveReap(orchd.PeerDriveReap{Action: orchd.PeerDriveReapActionReap, Key: string(row.ID), Actor: orchd.NonEmpty(actor)})
			if err != nil {
				return orchd.LeaseResult{}, err
			}
			if _, err := driveOnHost(ctx, state, hostLink, request); err != nil {
				return orchd.LeaseResult{}, err
			}
			return reapResolved(ctx, db, state.Control, row, true)
		},
	})
}

// reapForPeer reaps an agent this host runs, for a linked host's orchd that asked for it. One already
// gone from this store is nothing to reap.
func reapForPeer(ctx context.Context, liveness *processplace.Liveness, db *store.Store, prompts *control.Prompts, key string) ([]orchd.LeaseResult, error) {
	row, err := db.AgentByID(ctx, types.AgentId(key))
	if err != nil {
		return nil, err
	}
	if row == nil {
		return []orchd.LeaseResult{}, nil
	}
	reaped, err := reapAgent(ctx, liveness, db, prompts, key)
	if err != nil {
		return nil, err
	}
	return []orchd.LeaseResult{reaped}, nil
}

// Reap reaps one agent, or every dead candidate.
func Reap(ctx context.Context, state *server.DaemonState, params wire.ReapParams) (wire.ReapResult, error) {
	if params.Dead.Set && params.Dead.Value {
		actor, err := actorOrDie(params.Actor)
		if err != nil {
			return wire.ReapResult{}, err
		}
		candidates, err := classifiedReapCandidates(ctx, state.Liveness, state.Directory, state.Store.Get(), types.AgentId(actor))
		if err != nil {
			return wire.ReapResult{}, err
		}
		reaped := []orchd.LeaseResult{}
		for _, candidate := range candidates {
			if candidate.Classification != orchd.ReapCandidateClassificationDead {
				continue
			}
			one, err := reapAnywhere(ctx, state, candidate.Id, params.Actor)
			if err != nil {
				return wire.ReapResult{}, err
			}
			reaped = append(reaped, one)
		}
		return wire.ReapResult{Reaped: reaped}, nil
	}
	if params.Target == "" {
		return wire.ReapResult{}, errors.New("reap names a target or asks for --dead")
	}
	one, err := reapAnywhere(ctx, state, params.Target, params.Actor)
	if err != nil {
		return wire.ReapResult{}, err
	}
	return wire.ReapResult{Reaped: []orchd.LeaseResult{one}}, nil
}

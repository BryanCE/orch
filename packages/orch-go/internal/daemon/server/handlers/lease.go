package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ChromeOutcome is what a rename did to the pane showing the agent, apart from the name orch records.
type ChromeOutcome struct {
	Chrome      orchd.ChromeState `json:"chrome"`
	ChromeError *string           `json:"chromeError"`
}

// adoptedAgent is one result of an adopt.
type adoptedAgent = struct {
	Adopted bool   `json:"adopted"`
	Id      string `json:"id"`
	Name    string `json:"name"`
}

// ReapOwnershipLeased is the ownership of a reap candidate a holder leases.
type ReapOwnershipLeased struct {
	Holder string
}

// Kind names the ownership as leased.
func (ReapOwnershipLeased) Kind() string { return "leased" }

// ReapOwnershipUnleased is the ownership of a reap candidate no holder leases.
type ReapOwnershipUnleased struct {
	Reason string
}

// Kind names the ownership as unleased.
func (ReapOwnershipUnleased) Kind() string { return "unleased" }

// leaseLogFields encodes log fields the way a logger takes them.
func leaseLogFields(fields map[string]any) map[string]types.LogValue {
	encoded := make(map[string]types.LogValue, len(fields))
	for name, value := range fields {
		raw, _ := json.Marshal(value)
		encoded[name] = types.LogValue(raw)
	}
	return encoded
}

// liveRecordedProcess reports whether the process recorded for an agent is alive, wherever it runs.
func liveRecordedProcess(ctx context.Context, db *store.Store, agentID string) (bool, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	return processplace.RecordedProcessIsLive(ctx, db, agentID, linked)
}

// leaseNow is the time a lease write is stamped with: the one given, or now.
func leaseNow(opts types.LeaseOptions) int64 {
	if opts.Now != nil {
		return *opts.Now
	}
	return time.Now().UnixMilli()
}

// actorOrDie is the orch a lease verb acts as. A caller with no registered identity holds nothing.
func actorOrDie(actor *string) (string, error) {
	if actor == nil {
		return "", errors.New("orch has no row for this caller; run orch whoami to register it.")
	}
	return *actor, nil
}

// ResolveTarget resolves a target to an agent: C4d - resolving a target to an id is ONE operation at the
// boundary, never a lookup re-spelled per command. C4c - names carry no uniqueness: an id always wins, a
// unique name resolves, and several matches is a lookup that found more than one agent and asks which id
// was meant.
func ResolveTarget(ctx context.Context, db *store.Store, target string) (types.AgentRow, error) {
	exact, err := db.AgentByID(ctx, target)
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
		row, err := db.AgentByID(ctx, ids[0])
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
	return row.ID
}

func liveDescendants(ctx context.Context, db *store.Store, parentID string, result []types.AgentRow) ([]types.AgentRow, error) {
	children, err := db.ChildrenOf(ctx, parentID)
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

func allDescendants(ctx context.Context, db *store.Store, parentID string, result []types.AgentRow) ([]types.AgentRow, error) {
	children, err := db.ChildrenOf(ctx, parentID)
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
func assertNotHeldByLiveForeignOrch(ctx context.Context, db *store.Store, row types.AgentRow, holderID string, orchID *string, opts types.LeaseOptions) error {
	if orchID != nil && holderID == *orchID {
		return nil
	}
	if opts.Steal != nil && *opts.Steal {
		return nil
	}
	live, err := liveRecordedProcess(ctx, db, holderID)
	if err != nil {
		return err
	}
	if !live {
		return nil
	}
	return fmt.Errorf("%s is leased by live orch %s.", displayName(row), holderID)
}

// DetachAgent releases the caller's lease, or expires a stale one. An already-unleased agent is a
// friendly no-op.
//
// Rule 11: a lease is mutual exclusion, and only a LIVE holder excludes anyone. A dead holder's lease is
// a stale row, and refusing to release it strands the agent permanently - every driving verb is gated on
// that same lease, so detach is the only way out and must never be blocked by the thing it exists to
// clear. C4: taking it from a LIVE orch is deliberate, and that is what --steal is.
func DetachAgent(ctx context.Context, db *store.Store, target, orchID string, opts types.LeaseOptions) (wire.DetachResult, error) {
	now := leaseNow(opts)
	row, err := ResolveTarget(ctx, db, target)
	if err != nil {
		return wire.DetachResult{}, err
	}
	lease, err := db.CurrentLease(ctx, row.ID)
	if err != nil {
		return wire.DetachResult{}, err
	}
	if lease == nil {
		return wire.DetachResult{Id: row.ID, Name: displayName(row), Released: false}, nil
	}
	if lease.OrchID != orchID {
		if err := assertNotHeldByLiveForeignOrch(ctx, db, row, lease.OrchID, &orchID, opts); err != nil {
			return wire.DetachResult{}, err
		}
		// Closed as "expired", not "released": no caller held it to release.
		if err := db.ExpireLease(ctx, row.ID, now); err != nil {
			return wire.DetachResult{}, err
		}
		return wire.DetachResult{Id: row.ID, Name: displayName(row), Released: true}, nil
	}
	if err := db.ReleaseLease(ctx, row.ID, orchID, now, nil); err != nil {
		return wire.DetachResult{}, err
	}
	return wire.DetachResult{Id: row.ID, Name: displayName(row), Released: true}, nil
}

// AdoptAgent adopts an unleased agent, one whose holder is no longer alive, or - with --steal - one a
// live orch still holds. C5: this writes lease rows and nothing else, so the agent is not reset, not
// re-attached, and loses no context.
func AdoptAgent(ctx context.Context, db *store.Store, target, orchID string, opts types.LeaseOptions) (adoptedAgent, error) {
	now := leaseNow(opts)
	row, err := ResolveTarget(ctx, db, target)
	if err != nil {
		return adoptedAgent{}, err
	}
	if row.Ending != nil {
		return adoptedAgent{}, fmt.Errorf("%s has ended and cannot be adopted.", displayName(row))
	}
	if row.ID == orchID {
		return adoptedAgent{}, fmt.Errorf("Cannot adopt the calling orch agent %s.", displayName(row))
	}
	if row.SpawnedBy == nil {
		return adoptedAgent{}, fmt.Errorf("%s is a root (a terminal or a harness session); orch adopts only spawned agents.", displayName(row))
	}
	lease, err := db.CurrentLease(ctx, row.ID)
	if err != nil {
		return adoptedAgent{}, err
	}
	if lease != nil && lease.OrchID == orchID {
		return adoptedAgent{Id: row.ID, Name: displayName(row), Adopted: false}, nil
	}
	if lease != nil {
		if err := assertNotHeldByLiveForeignOrch(ctx, db, row, lease.OrchID, &orchID, opts); err != nil {
			return adoptedAgent{}, err
		}
	}
	if _, err := db.AdoptLease(ctx, row.ID, orchID, now); err != nil {
		return adoptedAgent{}, err
	}
	return adoptedAgent{Id: row.ID, Name: displayName(row), Adopted: true}, nil
}

// RenameTarget renames an agent in the store. C4f - an agent may rename ITSELF with no lease in force,
// because acting on itself is not driving. Renaming ANOTHER agent is driving, so it meets the same
// live-foreign-holder gate as dispatch/message/model/reset.
func RenameTarget(ctx context.Context, db *store.Store, target string, callerID *string, name string) (orchd.LeaseResult, error) {
	row, err := ResolveTarget(ctx, db, target)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	var lease *types.Lease
	if callerID == nil || row.ID != *callerID {
		lease, err = db.CurrentLease(ctx, row.ID)
		if err != nil {
			return orchd.LeaseResult{}, err
		}
	}
	if lease != nil {
		if err := assertNotHeldByLiveForeignOrch(ctx, db, row, lease.OrchID, callerID, types.LeaseOptions{}); err != nil {
			return orchd.LeaseResult{}, err
		}
	}
	// A name is free when no live agent in the same space holds it.
	views, err := db.AgentViews(ctx)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	open := map[string]orchd.AgentView{}
	for _, view := range views {
		if view.EndedAt == nil {
			open[view.Id] = view
		}
	}
	entries, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	held := make(map[string]*orchd.PresenceEntry, len(entries))
	for key, entry := range entries {
		entry := entry
		held[key] = &entry
	}
	view, err := db.AgentView(ctx, row.ID)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	var space *string
	if view != nil {
		space = view.Environment.Space
	}
	if err := policy.AssertNameFree(open, held, name, space); err != nil {
		return orchd.LeaseResult{}, err
	}
	renamed, err := db.RenameAgent(ctx, row.ID, name)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	if !renamed {
		return orchd.LeaseResult{}, fmt.Errorf("No agent matches \"%s\".", target)
	}
	return orchd.LeaseResult{Id: row.ID, Name: name}, nil
}

// LeasedAgents is C7 - the LIVE view groups by lease. History groups by provenance, which is
// `packMembers`/`childrenOf` and never this.
func LeasedAgents(ctx context.Context, db *store.Store, orchID string) ([]types.AgentRow, error) {
	leases, err := db.LeasesByOrch(ctx, orchID)
	if err != nil {
		return nil, err
	}
	rows := []types.AgentRow{}
	for _, lease := range leases {
		row, err := db.AgentByID(ctx, lease.AgentID)
		if err != nil {
			return nil, err
		}
		if row != nil {
			rows = append(rows, *row)
		}
	}
	return rows, nil
}

// ReapAgent deletes an agent subtree after proving no live descendant or process remains.
func ReapAgent(ctx context.Context, db *store.Store, target string) (orchd.LeaseResult, error) {
	row, err := ResolveTarget(ctx, db, target)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	live, err := liveRecordedProcess(ctx, db, row.ID)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	return reapResolved(ctx, db, row, !live)
}

// reapResolved deletes a resolved agent's subtree. `processEnded` is whether its own process is proven
// gone: by this host, or by the host it ran on, which reaped it there first.
func reapResolved(ctx context.Context, db *store.Store, row types.AgentRow, processEnded bool) (orchd.LeaseResult, error) {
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
		if err := presence.ReapAgentRecord(ctx, db, descendants[index].ID); err != nil {
			return orchd.LeaseResult{}, err
		}
	}
	if err := presence.ReapAgentRecord(ctx, db, row.ID); err != nil {
		return orchd.LeaseResult{}, err
	}
	return orchd.LeaseResult{Id: row.ID, Name: displayName(row)}, nil
}

// ReapCandidates classifies a candidate without reading the store or inspecting processes.
func ReapCandidates(rows []types.ReapCandidateInput) ([]orchd.ReapCandidate, error) {
	candidates := make([]orchd.ReapCandidate, 0, len(rows))
	for _, row := range rows {
		var classification orchd.ReapCandidateClassification
		var ownership orchd.ReapCandidate_Ownership
		switch held := row.Ownership.(type) {
		case ReapOwnershipLeased:
			classification = orchd.ReapCandidateClassificationHeld
			if err := ownership.FromReapCandidateOwnership0(orchd.ReapCandidateOwnership0{Holder: held.Holder, Kind: orchd.ReapCandidateOwnership0KindLeased}); err != nil {
				return nil, err
			}
		case ReapOwnershipUnleased:
			if row.ProcessLive {
				classification = orchd.ReapCandidateClassificationIdle
			} else {
				classification = orchd.ReapCandidateClassificationDead
			}
			if err := ownership.FromReapCandidateOwnership1(orchd.ReapCandidateOwnership1{Kind: orchd.ReapCandidateOwnership1KindUnleased, Reason: orchd.ReapCandidateOwnership1Reason(held.Reason)}); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unknown reap ownership %v", row.Ownership)
		}
		candidates = append(candidates, orchd.ReapCandidate{
			Classification: classification,
			CreatedAt:      float64(row.CreatedAt),
			HarnessId:      row.HarnessId,
			Id:             row.Id,
			Name:           row.Name,
			Ownership:      ownership,
			ProcessLive:    row.ProcessLive,
		})
	}
	return candidates, nil
}

func reapOwnership(ctx context.Context, directory types.OrchDir, db *store.Store, agentID, callerID string) (types.ReapOwnership, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	drive := agent.DeriveDriveState(ctx, agentID, types.DriveStateOptions{Directory: &directory, CurrentOrchID: &callerID}, db, linked)
	switch drive.Kind {
	case orchd.DriveStateKindLeased:
		return ReapOwnershipLeased{Holder: drive.Owner}, nil
	case orchd.DriveStateKindUnleased:
		reason := string(orchd.ReapCandidateOwnership1ReasonNone)
		if drive.Owner == shared.DeadHolderDriver {
			reason = string(orchd.ReapCandidateOwnership1ReasonHolderGone)
		}
		return ReapOwnershipUnleased{Reason: reason}, nil
	default:
		return nil, fmt.Errorf("unknown drive state %s", drive.Kind)
	}
}

func classifiedReapCandidates(ctx context.Context, directory types.OrchDir, db *store.Store, callerID string) ([]orchd.ReapCandidate, error) {
	live, err := db.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	inputs := []types.ReapCandidateInput{}
	for _, row := range live {
		if row.ID == callerID || row.SessionToken != nil {
			continue
		}
		ownership, err := reapOwnership(ctx, directory, db, row.ID, callerID)
		if err != nil {
			return nil, err
		}
		processLive, err := liveRecordedProcess(ctx, db, row.ID)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, types.ReapCandidateInput{
			Id:          row.ID,
			Name:        displayName(row),
			HarnessId:   row.HarnessID,
			CreatedAt:   int64(row.CreatedAt),
			Ownership:   ownership,
			ProcessLive: processLive,
		})
	}
	return ReapCandidates(inputs)
}

// Detach releases the caller's lease on a target.
func Detach(ctx context.Context, state *server.DaemonState, params wire.DetachParams) (wire.DetachResult, error) {
	actor, err := actorOrDie(params.Actor)
	if err != nil {
		return wire.DetachResult{}, err
	}
	return DetachAgent(ctx, state.Store.Get(), params.Target, actor, types.LeaseOptions{Steal: params.Steal})
}

// Adopt adopts the named targets. `--all` adopts every orphan. A live holder's agent and a root (a
// terminal, a harness session) stay out: a sweep that took them would be the opposite of deliberate.
func Adopt(ctx context.Context, state *server.DaemonState, params wire.AdoptParams) (wire.AdoptResult, error) {
	db := state.Store.Get()
	orchID, err := actorOrDie(params.Actor)
	if err != nil {
		return wire.AdoptResult{}, err
	}
	results := []adoptedAgent{}
	if params.All == nil || !*params.All {
		if len(params.Targets) == 0 {
			return wire.AdoptResult{}, errors.New("adopt names its targets or asks for --all")
		}
		for _, target := range params.Targets {
			adopted, err := AdoptAgent(ctx, db, target, orchID, types.LeaseOptions{Steal: params.Steal})
			if err != nil {
				return wire.AdoptResult{}, err
			}
			results = append(results, adopted)
		}
		return wire.AdoptResult{Results: results}, nil
	}
	live, err := db.LiveAgents(ctx)
	if err != nil {
		return wire.AdoptResult{}, err
	}
	for _, row := range live {
		if row.ID == orchID {
			continue
		}
		orphan, err := authority.IsOrphan(ctx, db, row)
		if err != nil {
			return wire.AdoptResult{}, err
		}
		if orphan {
			adopted, err := AdoptAgent(ctx, db, row.ID, orchID, types.LeaseOptions{})
			if err != nil {
				return wire.AdoptResult{}, err
			}
			results = append(results, adopted)
		}
	}
	return wire.AdoptResult{Results: results}, nil
}

// Orphans is what `orch adopt` lists before the caller names any: every live orphan.
func Orphans(ctx context.Context, state *server.DaemonState) (wire.OrphansResult, error) {
	orphans, err := authority.OrphanAgents(ctx, state.Store.Get())
	if err != nil {
		return wire.OrphansResult{}, err
	}
	agents := make([]orchd.Orphan, 0, len(orphans))
	for _, orphan := range orphans {
		agents = append(agents, orchd.Orphan{Id: orphan.Id, Name: orphan.Name})
	}
	return wire.OrphansResult{Agents: agents}, nil
}

// Rename writes orch's name first and alone, then the agent's pane shows it where the agent runs; one
// on a linked host is renamed by that host's orchd in its own store and pane. A border that could not
// follow is reported, and never undoes the rename.
func Rename(ctx context.Context, state *server.DaemonState, params wire.RenameParams) (wire.RenameResult, error) {
	renamed, err := RenameTarget(ctx, state.Store.Get(), params.Target, params.Actor, params.Name)
	if err != nil {
		return wire.RenameResult{}, err
	}
	chrome, err := AtAgentHost(ctx, state, renamed.Id, AgentHostActs[ChromeOutcome]{
		Here: func(ctx context.Context, here types.HereAgent) (ChromeOutcome, error) {
			return showName(ctx, state, here, renamed.Name)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (ChromeOutcome, error) {
			var request orchd.PeerDrive
			if err := request.FromPeerDrive5(orchd.PeerDrive5{Action: orchd.PeerDrive5ActionRename, Key: renamed.Id, Name: renamed.Name, Actor: params.Actor}); err != nil {
				return ChromeOutcome{}, err
			}
			answer, err := DriveOnHost(ctx, state, hostLink, request)
			if err != nil {
				return ChromeOutcome{}, err
			}
			shown, err := answer.AsRename()
			if err != nil {
				return ChromeOutcome{}, err
			}
			return ChromeOutcome{Chrome: shown.Chrome, ChromeError: shown.ChromeError}, nil
		},
	})
	if err != nil {
		return wire.RenameResult{}, err
	}
	return wire.RenameResult{Id: renamed.Id, Name: renamed.Name, Chrome: chrome.Chrome, ChromeError: chrome.ChromeError}, nil
}

// RenameHere renames an agent this orchd runs, for a rename a linked host's orchd ruled on, and shows it.
func RenameHere(ctx context.Context, state *server.DaemonState, here types.HereAgent, name string) (ChromeOutcome, error) {
	if err := policy.AssertValidAgentName(name); err != nil {
		return ChromeOutcome{}, err
	}
	renamed, err := state.Store.Get().RenameAgent(ctx, string(here.ID), name)
	if err != nil {
		return ChromeOutcome{}, err
	}
	if !renamed {
		return ChromeOutcome{}, fmt.Errorf("No agent matches \"%s\".", here.ID)
	}
	return showName(ctx, state, here, name)
}

// showName lets the agent's environment show its new name: the plexer's agent name, then its pane
// border. An environment with neither has nothing to show, which is an answer (E14).
func showName(ctx context.Context, state *server.DaemonState, here types.HereAgent, name string) (ChromeOutcome, error) {
	route, err := dispatch.ResolveTargetRoute(ctx, state.Store.Get(), here)
	if err != nil {
		return ChromeOutcome{}, err
	}
	if route == nil {
		return ChromeOutcome{Chrome: orchd.ChromeStateNone, ChromeError: nil}, nil
	}
	if naming := route.Backend.AgentNaming(); naming != nil && *naming != nil {
		if err := (*naming).RenameAgent(ctx, route.Handle, name); err != nil {
			return chromeFailed(state, here, route, err), nil
		}
	}
	labeling := route.Backend.Labeling()
	if labeling == nil || *labeling == nil {
		return ChromeOutcome{Chrome: orchd.ChromeStateNone, ChromeError: nil}, nil
	}
	if err := (*labeling).SetLabel(ctx, route.Handle, name); err != nil {
		return chromeFailed(state, here, route, err), nil
	}
	return ChromeOutcome{Chrome: orchd.ChromeStateRenamed, ChromeError: nil}, nil
}

func chromeFailed(state *server.DaemonState, here types.HereAgent, route *dispatch.TargetRoute, cause error) ChromeOutcome {
	message := util.ErrorMessage(cause)
	state.Services.Logger.Warn("rename.chrome-failed", leaseLogFields(map[string]any{"handle": fmt.Sprint(route.Handle), "error": message}), &types.LogContext{AgentID: leasePtr(string(here.ID))})
	return ChromeOutcome{Chrome: orchd.ChromeStateFailed, ChromeError: &message}
}

func leasePtr[T any](value T) *T { return &value }

// ReapCandidateList lists the agents reap would take.
func ReapCandidateList(ctx context.Context, state *server.DaemonState, params wire.ReapCandidatesParams) (wire.ReapCandidatesResult, error) {
	actor, err := actorOrDie(params.Actor)
	if err != nil {
		return wire.ReapCandidatesResult{}, err
	}
	candidates, err := classifiedReapCandidates(ctx, state.Directory, state.Store.Get(), actor)
	if err != nil {
		return wire.ReapCandidatesResult{}, err
	}
	return wire.ReapCandidatesResult{Candidates: candidates}, nil
}

// reapAnywhere reaps an agent where it runs. One on a linked host is reaped by that host's orchd first,
// which proves its process gone; then this host drops its own record of it. Never gated by a lease
// (Rule 11).
func reapAnywhere(ctx context.Context, state *server.DaemonState, target string, actor *string) (orchd.LeaseResult, error) {
	db := state.Store.Get()
	row, err := ResolveTarget(ctx, db, target)
	if err != nil {
		return orchd.LeaseResult{}, err
	}
	return AtAgentHost(ctx, state, row.ID, AgentHostActs[orchd.LeaseResult]{
		Here: func(ctx context.Context, _ types.HereAgent) (orchd.LeaseResult, error) {
			return ReapAgent(ctx, db, row.ID)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (orchd.LeaseResult, error) {
			var request orchd.PeerDrive
			if err := request.FromPeerDrive8(orchd.PeerDrive8{Action: orchd.PeerDrive8ActionReap, Key: row.ID, Actor: actor}); err != nil {
				return orchd.LeaseResult{}, err
			}
			if _, err := DriveOnHost(ctx, state, hostLink, request); err != nil {
				return orchd.LeaseResult{}, err
			}
			return reapResolved(ctx, db, row, true)
		},
	})
}

// ReapForPeer reaps an agent this host runs, for a linked host's orchd that asked for it. One already
// gone from this store is nothing to reap.
func ReapForPeer(ctx context.Context, db *store.Store, key string) ([]orchd.LeaseResult, error) {
	row, err := db.AgentByID(ctx, key)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return []orchd.LeaseResult{}, nil
	}
	reaped, err := ReapAgent(ctx, db, key)
	if err != nil {
		return nil, err
	}
	return []orchd.LeaseResult{reaped}, nil
}

// Reap reaps one agent, or every dead candidate.
func Reap(ctx context.Context, state *server.DaemonState, params wire.ReapParams) (wire.ReapResult, error) {
	if params.Dead != nil && *params.Dead {
		actor, err := actorOrDie(params.Actor)
		if err != nil {
			return wire.ReapResult{}, err
		}
		candidates, err := classifiedReapCandidates(ctx, state.Directory, state.Store.Get(), actor)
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
	if params.Target == nil {
		return wire.ReapResult{}, errors.New("reap names a target or asks for --dead")
	}
	one, err := reapAnywhere(ctx, state, *params.Target, params.Actor)
	if err != nil {
		return wire.ReapResult{}, err
	}
	return wire.ReapResult{Reaped: []orchd.LeaseResult{one}}, nil
}

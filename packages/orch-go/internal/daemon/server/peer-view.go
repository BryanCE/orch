package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PeerView returns the fleet, read once per view: every agent composed, and its presence.
func PeerView(ctx context.Context, liveness *processplace.Liveness, db *store.Store, book *presence.Book, ownKey string, keys []string, allSpaces bool, callerProject string) (orchd.PeerView, error) {
	viewList, err := db.AgentViews(ctx)
	if err != nil {
		return orchd.PeerView{}, err
	}
	views := store.ViewsByID(viewList)
	presenceByID, err := book.LoadPresence(ctx)
	if err != nil {
		return orchd.PeerView{}, err
	}
	spaceOf := shared.SpaceOfIn(views)
	provenance := policy.ProvenanceOf(views)
	mayCrossFleets := policy.DepthOf(provenance, ownKey) == 0
	candidates := candidatePeerKeys(viewList, presenceByID, ownKey, keys)
	visible := visiblePeerKeys(candidates, provenance, ownKey, mayCrossFleets, spaceOf, allSpaces, callerProject, presenceByID)
	peerList := make([]orchd.PeerViewPeer, 0, len(visible))
	spaces := make(map[string]orchd.Optional[string], len(visible))
	drive := make(map[string]orchd.DriveState, len(visible))
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return orchd.PeerView{}, err
	}
	driveState := agent.FleetDriveStates(agent.FleetLeaseFacts(ctx, liveness, db, views, linked), orchd.Some(ownKey))
	for _, key := range visible {
		entry, hasPresence := presenceByID[key]
		peerList = append(peerList, peerViewPeerFor(key, views[key], entry, hasPresence))
		spaces[key] = spaceOf(key)
		state, err := driveState(types.AgentId(key))
		if err != nil {
			return orchd.PeerView{}, err
		}
		drive[key] = state
	}
	return orchd.PeerView{Peers: peerList, Visible: visible, Spaces: spaces, Drive: drive}, nil
}

// candidatePeerKeys lists the agents other than the caller that are not alive, within the requested keys.
func candidatePeerKeys(viewList []orchd.AgentView, presenceByID map[string]types.PresenceEntry, ownKey string, keys []string) []string {
	candidates := make([]string, 0, len(viewList))
	for _, view := range viewList {
		entry, present := presenceByID[view.Id]
		if view.Id == ownKey || (present && !types.NotDead(&entry)) {
			continue
		}
		if len(keys) != 0 && !containsKey(keys, view.Id) {
			continue
		}
		candidates = append(candidates, view.Id)
	}
	return candidates
}

// visiblePeerKeys narrows the candidates to the ones this caller may see: its own fleet lineage when
// it cannot cross fleets, otherwise its space and, unless it asked for all spaces, its project.
func visiblePeerKeys(candidates []string, provenance map[string]policy.ProvenanceNode, ownKey string, mayCrossFleets bool, spaceOf func(string) orchd.Optional[string], allSpaces bool, callerProject string, presenceByID map[string]types.PresenceEntry) []string {
	if !mayCrossFleets {
		return lineagePeerKeys(candidates, provenance, ownKey)
	}
	visible := shared.ScopeToSpace(spaceOf, candidates, func(key string) string { return key }, spaceOf(ownKey), allSpaces)
	if allSpaces || callerProject == "" {
		return visible
	}
	return keysInCallerProject(visible, presenceByID, callerProject)
}

// lineagePeerKeys keeps the candidates that are an ancestor or a descendant of the caller.
func lineagePeerKeys(candidates []string, provenance map[string]policy.ProvenanceNode, ownKey string) []string {
	visible := make([]string, 0, len(candidates))
	for _, key := range candidates {
		if policy.IsDescendantOf(provenance, key, types.AgentId(ownKey)) || policy.IsDescendantOf(provenance, ownKey, types.AgentId(key)) {
			visible = append(visible, key)
		}
	}
	return visible
}

// keysInCallerProject keeps the keys with no known project, or whose project is the caller's.
func keysInCallerProject(keys []string, presenceByID map[string]types.PresenceEntry, callerProject string) []string {
	filtered := make([]string, 0, len(keys))
	for _, key := range keys {
		entry, ok := presenceByID[key]
		if !ok || entry.Status == nil || !entry.Status.Project.Set || entry.Status.Project.Value == callerProject {
			filtered = append(filtered, key)
		}
	}
	return filtered
}

// peerViewPeerFor composes one visible peer from its agent view and, when it has one, its presence.
func peerViewPeerFor(key string, view orchd.AgentView, entry types.PresenceEntry, hasPresence bool) orchd.PeerViewPeer {
	var status *orchd.PeerStatus
	var result orchd.Optional[string]
	if hasPresence {
		result = entry.Result
		status = peerStatusOf(entry.Status)
	}
	return orchd.PeerViewPeer{Key: key, Name: view.Name, Harness: string(view.HarnessId), SpawnedBy: view.SpawnedBy, SpawnedByName: view.SpawnedByName, Worktree: view.Environment.Worktree, Branch: view.Environment.Branch, Status: status, Result: result}
}

// peerStatusOf copies an agent's status row into a peer status, or returns nil when it has none.
func peerStatusOf(row *orchd.AgentStatusRow) *orchd.PeerStatus {
	if row == nil {
		return nil
	}
	return &orchd.PeerStatus{State: row.State, Task: row.Task, LastText: row.LastText, ModelId: row.ModelId, Thinking: row.Thinking, ContextPercent: row.ContextPercent, SessionPath: row.SessionPath, Project: row.Project}
}

func containsKey(keys []string, key string) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PeerView returns the fleet, read once per view: every agent composed, and its presence.
func PeerView(ctx context.Context, db *store.Store, ownKey string, keys []string, allSpaces bool, callerProject *string, alive func(holderID string) bool) (orchd.PeerView, error) {
	viewList, err := db.AgentViews(ctx)
	if err != nil {
		return orchd.PeerView{}, err
	}
	views := make(map[string]orchd.AgentView, len(viewList))
	for _, view := range viewList {
		views[view.Id] = view
	}
	presenceByID, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return orchd.PeerView{}, err
	}
	spaceOf := shared.SpaceOfIn(views)
	provenance := provenanceMap(views)
	mayCrossFleets := policy.DepthOf(provenance, ownKey) == 0
	candidates := make([]string, 0, len(views))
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
	visible := make([]string, 0, len(candidates))
	if !mayCrossFleets {
		for _, key := range candidates {
			if policy.IsDescendantOf(provenance, key, ownKey) || policy.IsDescendantOf(provenance, ownKey, key) {
				visible = append(visible, key)
			}
		}
	} else {
		currentSpace := ownKey
		visible = shared.ScopeToSpace(spaceOf, candidates, func(key string) *string { return &key }, spaceOf(&currentSpace), allSpaces)
		if !allSpaces && callerProject != nil {
			filtered := make([]string, 0, len(visible))
			for _, key := range visible {
				entry, ok := presenceByID[key]
				if !ok || entry.Status == nil || entry.Status.Project == nil || *entry.Status.Project == *callerProject {
					filtered = append(filtered, key)
				}
			}
			visible = filtered
		}
	}
	peerList := make([]orchd.PeerViewPeer, 0, len(visible))
	spaces := make(map[string]*string, len(visible))
	drive := make(map[string]orchd.DriveState, len(visible))
	leaseFacts := shared.LeaseFacts{
		ViewOf: func(id string) (*orchd.AgentView, error) {
			view, ok := views[id]
			if !ok {
				return nil, nil
			}
			return &view, nil
		},
		HolderAlive: func(id string) (bool, error) { return alive(id), nil },
	}
	driveState := agent.FleetDriveStates(leaseFacts, stringPointer(ownKey))
	for _, key := range visible {
		view := views[key]
		entry, hasPresence := presenceByID[key]
		var status *orchd.PeerStatus
		var result *string
		if hasPresence {
			result = entry.Result
			if entry.Status != nil {
				row := entry.Status
				status = &orchd.PeerStatus{State: row.State, Task: row.Task, LastText: row.LastText, ModelId: row.ModelId, Thinking: row.Thinking, ContextPercent: row.ContextPercent, SessionPath: row.SessionPath, Project: row.Project}
			}
		}
		peerList = append(peerList, orchd.PeerViewPeer{Key: key, Name: view.Name, Harness: string(view.HarnessId), SpawnedBy: view.SpawnedBy, SpawnedByName: view.SpawnedByName, Worktree: view.Environment.Worktree, Branch: view.Environment.Branch, Status: status, Result: result})
		spaces[key] = spaceOf(&key)
		state, err := driveState(key)
		if err != nil {
			return orchd.PeerView{}, err
		}
		drive[key] = state
	}
	return orchd.PeerView{Peers: &peerList, Visible: visible, Spaces: spaces, Drive: drive}, nil
}

func provenanceMap(views map[string]orchd.AgentView) map[string]policy.ProvenanceNode {
	lookup := make(map[string]policy.ProvenanceNode, len(views))
	for id, view := range views {
		lookup[id] = policy.ProvenanceNode{SpawnedBy: view.SpawnedBy}
	}
	return lookup
}

func containsKey(keys []string, key string) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

func stringPointer(value string) *string { return &value }


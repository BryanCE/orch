package self

import (
	"context"

	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

type CallerSelfParams struct {
	Caller orchd.Caller `json:"caller"`
}

// CallerSelf says who the caller is: its id, kind, space, view, depth and stored identity.
func CallerSelf(ctx context.Context, db *store.Store, params CallerSelfParams) (orchd.SelfResult, error) {
	credential := params.Caller
	self, err := selfid.SelfIdentityOf(ctx, db, credential)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	result := orchd.SelfResult{Kind: orchd.CallerKind(kind), Depth: 0}
	if self == nil {
		return result, nil
	}
	result.Id = &self.ID
	result.Space, err = selfid.SpaceOfAgent(ctx, db, self.ID)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	result.View, err = db.AgentView(ctx, self.ID)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	if result.View != nil {
		views, viewErr := db.AgentViews(ctx)
		if viewErr != nil {
			return orchd.SelfResult{}, viewErr
		}
		lookup := make(map[string]policy.ProvenanceNode, len(views))
		for _, view := range views {
			lookup[view.Id] = policy.ProvenanceNode{SpawnedBy: view.SpawnedBy}
		}
		result.Depth = int64(policy.DepthOf(lookup, self.ID))
	}
	row, err := db.AgentByID(ctx, self.ID)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	if row == nil {
		return result, nil
	}
	storedProcess, err := db.CallerProcess(ctx, self.ID)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	stored := &orchd.StoredIdentity{SessionToken: row.SessionToken}
	if row.ClaimedAt != nil {
		claimedAt := *row.ClaimedAt
		stored.ClaimedAt = &claimedAt
	}
	if storedProcess != nil {
		host, hostErr := db.HostByID(ctx, orchd.HostId(storedProcess.Host))
		if hostErr != nil {
			return orchd.SelfResult{}, hostErr
		}
		entry, presenceErr := presence.PresenceEntry(ctx, db, self.ID)
		if presenceErr != nil {
			return orchd.SelfResult{}, presenceErr
		}
		liveness := orchd.LivenessDead
		if entry != nil {
			liveness = entry.Liveness
		}
		stored.Process = &struct {
			Host       *orchd.HostIdentity `json:"host"`
			Liveness   orchd.Liveness      `json:"liveness"`
			Pid        int64               `json:"pid"`
			Since      float64             `json:"since"`
			StartToken *string             `json:"startToken"`
		}{Host: host, Liveness: liveness, Pid: storedProcess.Pid, Since: float64(storedProcess.Since), StartToken: storedProcess.StartToken}
	}
	result.Stored = stored
	return result, nil
}

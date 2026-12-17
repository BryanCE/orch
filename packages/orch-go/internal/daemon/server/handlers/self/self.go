package self

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type CallerSelfParams struct {
	Caller orchd.Caller `json:"caller"`
}

// CallerSelf says who the caller is: its id, kind, space, view, depth and stored identity.
func CallerSelf(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, params CallerSelfParams) (orchd.SelfResult, error) {
	credential := params.Caller
	self, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	kind, err := authority.CallerKindOf(ctx, thisHost, db, credential)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	result := orchd.SelfResult{Kind: kind, Depth: 0}
	if self == nil {
		return result, nil
	}
	result.Id = orchd.Some(string(self.ID))
	space, err := selfid.SpaceOfAgent(ctx, db, string(self.ID))
	if err != nil {
		return orchd.SelfResult{}, err
	}
	result.Space = space
	result.View, err = db.AgentView(ctx, self.ID)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	if result.View != nil {
		depth, depthErr := agentDepthOf(ctx, db, self.ID)
		if depthErr != nil {
			return orchd.SelfResult{}, depthErr
		}
		result.Depth = depth
	}
	stored, err := storedIdentityOf(ctx, db, book, self.ID)
	if err != nil {
		return orchd.SelfResult{}, err
	}
	result.Stored = stored
	return result, nil
}

// agentDepthOf counts the ancestors of an agent through its spawn provenance.
func agentDepthOf(ctx context.Context, db *store.Store, agentID types.AgentId) (int64, error) {
	views, err := db.AgentViews(ctx)
	if err != nil {
		return 0, err
	}
	lookup := make(map[string]policy.ProvenanceNode, len(views))
	for _, view := range views {
		lookup[view.Id] = policy.ProvenanceNode{SpawnedBy: view.SpawnedBy}
	}
	return int64(policy.DepthOf(lookup, string(agentID))), nil
}

// storedIdentityOf reads the agent's stored session, claim time and process. It is nil when the agent row is gone.
func storedIdentityOf(ctx context.Context, db *store.Store, book *presence.Book, agentID types.AgentId) (*orchd.StoredIdentity, error) {
	row, err := db.AgentByID(ctx, agentID)
	if err != nil || row == nil {
		return nil, err
	}
	stored := &orchd.StoredIdentity{SessionToken: row.SessionToken}
	if row.ClaimedAt.Set {
		stored.ClaimedAt = orchd.Some(row.ClaimedAt.Value)
	}
	storedProcess, err := db.CallerProcess(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if storedProcess == nil {
		return stored, nil
	}
	process, err := storedProcessOf(ctx, db, book, agentID, storedProcess)
	if err != nil {
		return nil, err
	}
	stored.Process = process
	return stored, nil
}

// storedProcessOf builds an agent's stored process with its host and current liveness.
func storedProcessOf(ctx context.Context, db *store.Store, book *presence.Book, agentID types.AgentId, storedProcess *store.StoredProcess) (*orchd.StoredProcess, error) {
	host, err := db.HostByID(ctx, orchd.HostId(storedProcess.Host))
	if err != nil {
		return nil, err
	}
	entry, err := book.PresenceEntry(ctx, agentID)
	if err != nil {
		return nil, err
	}
	liveness := orchd.LivenessDead
	if entry != nil {
		liveness = entry.Liveness
	}
	return &orchd.StoredProcess{Host: host, Liveness: liveness, Pid: storedProcess.Pid, Since: float64(storedProcess.Since), StartToken: storedProcess.StartToken}, nil
}

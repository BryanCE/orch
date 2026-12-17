package authority

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CallerOwns reports whether the caller may drive an agent: it holds the open lease, or it is the human operator of the agent's space. Ownership is the lease and nothing else (Rule 11).
func CallerOwns(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, agentID types.AgentId, holder orchd.Optional[string]) (bool, error) {
	token, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
	if err != nil || token == nil {
		return false, err
	}
	if holder.Set && holder.Value == string(token.ID) {
		return true, nil
	}
	kind, err := CallerKindOf(ctx, thisHost, db, credential)
	if err != nil || kind != "operator" {
		return false, err
	}
	actorSpace, err := selfid.SpaceOfAgent(ctx, db, string(token.ID))
	if err != nil || !actorSpace.Set {
		return false, err
	}
	return OperatorControls(ctx, db, string(token.ID), string(agentID), actorSpace.Value, true)
}

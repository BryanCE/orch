package authority

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CallerAuthority returns the authority of a caller, or nil when an unregistered caller has none.
func CallerAuthority(kind types.CallerKind, self *types.SelfIdentity) *types.CloseAuthority {
	if kind == orchd.CallerKindOperator {
		return &types.CloseAuthority{Kind: "human"}
	}
	if self == nil {
		return nil
	}
	return &types.CloseAuthority{Kind: "agent", AgentID: self.ID}
}

// OwnsAgent reports whether ownerId owns agentId: itself, a provenance descendant at any depth, or an agent it holds an open lease on.
func OwnsAgent(ctx context.Context, db *store.Store, ownerId, agentId string) (bool, error) {
	if ownerId == agentId {
		return true, nil
	}
	seen := map[string]bool{}
	current := agentId
	for current != "" && !seen[current] {
		seen[current] = true
		view, err := db.AgentView(ctx, current)
		if err != nil {
			return false, err
		}
		if view == nil || !view.SpawnedBy.Set {
			break
		}
		if view.SpawnedBy.Value == ownerId {
			return true, nil
		}
		current = view.SpawnedBy.Value
	}
	return db.HoldsLease(ctx, agentId, ownerId)
}

// Sweeps reports whether a close --all from callerId takes agentId: the caller's own tree, never the caller.
func Sweeps(ctx context.Context, db *store.Store, callerId, agentId string) (bool, error) {
	if callerId == agentId {
		return false, nil
	}
	return OwnsAgent(ctx, db, callerId, agentId)
}

// RefuseClose returns nil when the caller may end this agent; otherwise it returns the refusal to print.
func RefuseClose(ctx context.Context, db *store.Store, authority types.CloseAuthority, agentId string) (*string, error) {
	if authority.Kind == "human" {
		return nil, nil
	}
	owns, err := OwnsAgent(ctx, db, authority.AgentID, agentId)
	if err != nil {
		return nil, err
	}
	if owns {
		return nil, nil
	}
	view, err := db.AgentView(ctx, agentId)
	if err != nil {
		return nil, err
	}
	name := agentId
	var owner *string
	if view != nil {
		if view.Name != "" {
			name = view.Name
		}
		owner = view.SpawnedByName.Pointer()
		if owner == nil {
			owner = view.SpawnedBy.Pointer()
		}
	}
	var refusal string
	if owner == nil {
		refusal = "cannot close " + name + ": it is not yours to close. Ask the user."
	} else {
		refusal = "cannot close " + name + ": it belongs to " + *owner + ". Ask " + *owner + ", or ask the user."
	}
	return &refusal, nil
}

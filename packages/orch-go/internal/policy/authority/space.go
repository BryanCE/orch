package authority

import (
	"context"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// SpaceOf returns the space an agent is composed into, read from the store.
func SpaceOf(ctx context.Context, db *store.Store, id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}
	view, err := db.AgentView(ctx, *id)
	if err != nil || view == nil {
		return nil, err
	}
	return view.Environment.Space, nil
}

// OperatorControls reports whether the human operator of a space controls an agent keyed into it.
func OperatorControls(ctx context.Context, db *store.Store, actor, agentKey, actorSpace *string, actorIsOperator bool) (bool, error) {
	if actor == nil || !actorIsOperator {
		return false, nil
	}
	targetSpace, err := SpaceOf(ctx, db, agentKey)
	if err != nil {
		return false, err
	}
	return shared.SameSpace(actorSpace, targetSpace), nil
}

// RepoRootOf returns the repo an agent's cwd sits in. With no space set, this is the reachability boundary.
func RepoRootOf(cwd *string) (*string, error) {
	if cwd == nil || *cwd == "" {
		return nil, nil
	}
	root, err := worktrees.RepositoryRootOf(*cwd)
	if err != nil || root != nil {
		return root, err
	}
	absolute, err := filepath.Abs(*cwd)
	if err != nil {
		return nil, err
	}
	return &absolute, nil
}

func repoRootFor(ctx context.Context, db *store.Store, key *string) (*string, error) {
	if key == nil {
		return nil, nil
	}
	here, err := processplace.HereAgentIfAny(ctx, db, *key)
	if err != nil || here == nil {
		return nil, err
	}
	location, err := db.AgentLocation(ctx, string(here.ID))
	if err != nil || location == nil {
		return nil, err
	}
	return RepoRootOf(&location.Cwd)
}

// WallRefusal is the space wall's answer that a message or write may not cross: an answer, not a fault.
type WallRefusal struct {
	Reason string
}

func (r *WallRefusal) Error() string { return r.Reason }

// WallSubject is what crosses the wall, named in the refusal when the wall gives no reason.
type WallSubject string

const (
	WallSubjectMessage WallSubject = "message"
	WallSubjectWrite   WallSubject = "write"
)

// PassWall is nil when the wall lets subject through, and the wall's *WallRefusal when it does not.
func PassWall(ctx context.Context, db *store.Store, ownKey, targetKey *string, crossSpace bool, subject WallSubject) error {
	wall, err := CheckWall(ctx, db, ownKey, targetKey, crossSpace)
	if err != nil {
		return err
	}
	if wall.Allowed {
		return nil
	}
	reason := "space wall denied the " + string(subject)
	if wall.Reason != nil {
		reason = *wall.Reason
	}
	return &WallRefusal{Reason: reason}
}

// CheckWall decides whether a caller may cross the space wall.
func CheckWall(ctx context.Context, db *store.Store, ownKey, targetKey *string, crossSpace bool) (types.WallDecision, error) {
	ownSpace, err := SpaceOf(ctx, db, ownKey)
	if err != nil {
		return types.WallDecision{}, err
	}
	targetSpace, err := SpaceOf(ctx, db, targetKey)
	if err != nil {
		return types.WallDecision{}, err
	}
	if shared.SameSpace(ownSpace, targetSpace) || crossSpace {
		return types.WallDecision{Allowed: true}, nil
	}
	if ownSpace == nil && targetSpace == nil {
		ownRepo, err := repoRootFor(ctx, db, ownKey)
		if err != nil {
			return types.WallDecision{}, err
		}
		targetRepo, err := repoRootFor(ctx, db, targetKey)
		if err != nil {
			return types.WallDecision{}, err
		}
		if ownRepo == nil || targetRepo == nil || *ownRepo == *targetRepo {
			return types.WallDecision{Allowed: true}, nil
		}
		target := "unknown"
		if targetKey != nil {
			target = *targetKey
		}
		reason := "space wall: no space is set, so the boundary is the repo root — " + *ownRepo + " cannot write to " + *targetRepo + " (" + target + ")"
		return types.WallDecision{Allowed: false, Reason: &reason}, nil
	}
	if ownSpace == nil || targetSpace == nil {
		return types.WallDecision{Allowed: true}, nil
	}
	target := "unknown"
	if targetKey != nil {
		target = *targetKey
	}
	reason := "space wall: actor space " + *ownSpace + " cannot write to target space " + *targetSpace + " (" + target + ")"
	return types.WallDecision{Allowed: false, Reason: &reason}, nil
}

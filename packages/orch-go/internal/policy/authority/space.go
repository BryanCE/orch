package authority

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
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

// ErrWalled is the space wall's refusal: an agent may not message or write to an agent in another space.
var ErrWalled = errors.New("space wall")

// SpaceWall is nil when ownKey may reach targetKey, the reason wrapping ErrWalled when the space wall stands
// between them, or the store's fault.
func SpaceWall(ctx context.Context, db *store.Store, ownKey, targetKey *string, crossSpace bool) error {
	ownSpace, err := SpaceOf(ctx, db, ownKey)
	if err != nil {
		return err
	}
	targetSpace, err := SpaceOf(ctx, db, targetKey)
	if err != nil {
		return err
	}
	if shared.SameSpace(ownSpace, targetSpace) || crossSpace {
		return nil
	}
	target := "unknown"
	if targetKey != nil {
		target = *targetKey
	}
	if ownSpace == nil && targetSpace == nil {
		return repoWall(ctx, db, ownKey, targetKey, target)
	}
	if ownSpace == nil || targetSpace == nil {
		return nil
	}
	return fmt.Errorf("%w: actor space %s cannot write to target space %s (%s)", ErrWalled, *ownSpace, *targetSpace, target)
}

// repoWall is the space wall when neither side has a space: the repo root is the boundary.
func repoWall(ctx context.Context, db *store.Store, ownKey, targetKey *string, target string) error {
	ownRepo, err := repoRootFor(ctx, db, ownKey)
	if err != nil {
		return err
	}
	targetRepo, err := repoRootFor(ctx, db, targetKey)
	if err != nil {
		return err
	}
	if ownRepo == nil || targetRepo == nil || *ownRepo == *targetRepo {
		return nil
	}
	return fmt.Errorf("%w: no space is set, so the boundary is the repo root — %s cannot write to %s (%s)", ErrWalled, *ownRepo, *targetRepo, target)
}

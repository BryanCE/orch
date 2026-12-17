package authority

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// SpaceOf returns the space an agent is composed into, read from the store.
func SpaceOf(ctx context.Context, db *store.Store, id string) (orchd.Optional[string], error) {
	if id == "" {
		return orchd.Optional[string]{}, nil
	}
	view, err := db.AgentView(ctx, types.AgentId(id))
	if err != nil || view == nil {
		return orchd.Optional[string]{}, err
	}
	return view.Environment.Space, nil
}

// OperatorControls reports whether the human operator of a space controls an agent keyed into it.
func OperatorControls(ctx context.Context, db *store.Store, actor, agentKey string, actorSpace string, actorIsOperator bool) (bool, error) {
	if actor == "" || !actorIsOperator {
		return false, nil
	}
	targetSpace, err := SpaceOf(ctx, db, agentKey)
	if err != nil {
		return false, err
	}
	return targetSpace.Set && targetSpace.Value == actorSpace, nil
}

// RepoRootOf returns the repo an agent's cwd sits in. With no space set, this is the reachability boundary.
func RepoRootOf(cwd *string) (orchd.Optional[string], error) {
	if cwd == nil || *cwd == "" {
		return orchd.Optional[string]{}, nil
	}
	root, err := worktrees.RepositoryRootOf(*cwd)
	if err != nil || root.Set {
		return root, err
	}
	absolute, err := filepath.Abs(*cwd)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(absolute), nil
}

func repoRootFor(ctx context.Context, thisHost hosts.Here, db *store.Store, key string) (orchd.Optional[string], error) {
	if key == "" {
		return orchd.Optional[string]{}, nil
	}
	here, err := processplace.HereAgentIfAny(ctx, thisHost, db, key)
	if err != nil || here == nil {
		return orchd.Optional[string]{}, err
	}
	location, err := db.AgentLocation(ctx, here.ID)
	if err != nil || location == nil {
		return orchd.Optional[string]{}, err
	}
	return RepoRootOf(&location.Cwd)
}

// ErrWalled is the space wall's refusal: an agent may not message or write to an agent in another space.
var ErrWalled = errors.New("space wall")

// SpaceWall is nil when ownKey may reach targetKey, the reason wrapping ErrWalled when the space wall stands
// between them, or the store's fault.
func boundariesDiffer(left, right orchd.Optional[string]) bool {
	return left.Set && right.Set && left.Value != right.Value
}

func SpaceWall(ctx context.Context, thisHost hosts.Here, db *store.Store, ownKey string, targetKey string, crossSpace bool) error {
	ownSpace, err := SpaceOf(ctx, db, ownKey)
	if err != nil {
		return err
	}
	targetSpace, err := SpaceOf(ctx, db, targetKey)
	if err != nil {
		return err
	}
	if crossSpace {
		return nil
	}
	if !ownSpace.Set && !targetSpace.Set {
		return repoWall(ctx, thisHost, db, ownKey, targetKey)
	}
	if !boundariesDiffer(ownSpace, targetSpace) {
		return nil
	}
	return fmt.Errorf("%w: actor space %s cannot write to target space %s (%s)", ErrWalled, ownSpace.Value, targetSpace.Value, targetKey)
}

// repoWall is the space wall when neither side has a space: the repo root is the boundary.
func repoWall(ctx context.Context, thisHost hosts.Here, db *store.Store, ownKey string, targetKey string) error {
	ownRepo, err := repoRootFor(ctx, thisHost, db, ownKey)
	if err != nil {
		return err
	}
	targetRepo, err := repoRootFor(ctx, thisHost, db, targetKey)
	if err != nil {
		return err
	}
	if !boundariesDiffer(ownRepo, targetRepo) {
		return nil
	}
	return fmt.Errorf("%w: no space is set, so the boundary is the repo root — %s cannot write to %s (%s)", ErrWalled, ownRepo.Value, targetRepo.Value, targetKey)
}

package entities

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// entitySpace returns the space of an entity, using its explicit space before looking up its key.
func entitySpace(ctx context.Context, db *store.Store, entity orchd.Entity) (orchd.Optional[string], error) {
	if entity.Space.Set {
		return entity.Space, nil
	}
	return authority.SpaceOf(ctx, db, entity.Key)
}

// scopeEntitiesToSpaceFor scopes entities to the caller's space unless explicitly unscoped.
func scopeEntitiesToSpaceFor(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, entities []orchd.Entity, all bool) ([]orchd.Entity, error) {
	current, err := selfid.CallerSpaceOf(ctx, thisHost, db, credential)
	if err != nil {
		return nil, err
	}
	if all || !current.Set {
		return entities, nil
	}
	filtered := make([]orchd.Entity, 0, len(entities))
	for _, entity := range entities {
		space, err := entitySpace(ctx, db, entity)
		if err != nil {
			return nil, err
		}
		if shared.SameSpace(space, current) {
			filtered = append(filtered, entity)
		}
	}
	return filtered, nil
}

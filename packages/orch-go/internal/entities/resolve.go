package entities

import (
	"context"
	"strings"

	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func dedupeEntities(entities []orchd.Entity) []orchd.Entity {
	seen := make(map[string]struct{}, len(entities))
	result := make([]orchd.Entity, 0, len(entities))
	for _, entity := range entities {
		if _, ok := seen[entity.Key]; ok {
			continue
		}
		seen[entity.Key] = struct{}{}
		result = append(result, entity)
	}
	return result
}

func ambiguous(target string, entities []orchd.Entity) error {
	candidates := make([]types.AmbiguousCandidate, 0, len(entities))
	for _, entity := range entities {
		parts := make([]string, 0, 2)
		if entity.TabLabel != nil && *entity.TabLabel != "" {
			parts = append(parts, *entity.TabLabel)
		}
		if entity.Agent != nil && *entity.Agent != "" {
			parts = append(parts, *entity.Agent)
		}
		detail := strings.Join(parts, " ")
		var detailValue *string
		if detail != "" {
			detailValue = &detail
		}
		candidates = append(candidates, types.AmbiguousCandidate{Key: entity.Key, Name: entity.Name, Detail: detailValue})
	}
	return refusal.AmbiguousTargetRefusal(target, candidates)
}

func pointerString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func stillRunning(entity orchd.Entity) bool {
	return !entity.Ended && (entity.Presence == nil || types.NotDead(entity.Presence))
}

// CallerMayResolveFor reports whether the caller is an operator or currently holds the entity's lease.
func CallerMayResolveFor(ctx context.Context, db *store.Store, credential orchd.Caller, entity orchd.Entity) (bool, error) {
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return false, err
	}
	if kind == types.CallerKindOperator {
		return true, nil
	}
	caller, err := selfid.SelfIdentityOf(ctx, db, credential)
	if err != nil || caller == nil {
		return false, err
	}
	holds, err := db.HoldsLease(ctx, entity.Key, caller.ID)
	if err != nil {
		return false, nil
	}
	return holds, nil
}

// RefuseForeignTarget refuses a target that does not match an entity.
func RefuseForeignTarget(target string) error {
	return refusal.Die("No target matches \"" + target + "\". Run 'orch status' to list agents.")
}

func nameHolders(entities []orchd.Entity, localTarget string) []orchd.Entity {
	named := make([]orchd.Entity, 0)
	running := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if entity.Name == nil || *entity.Name != localTarget {
			continue
		}
		named = append(named, entity)
		if stillRunning(entity) {
			running = append(running, entity)
		}
	}
	if len(running) > 0 {
		return running
	}
	return named
}

func matchInPool(entities []orchd.Entity, target string) (*orchd.Entity, error) {
	addressed := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if entity.Key == target || (entity.PaneId != nil && *entity.PaneId == target) {
			addressed = append(addressed, entity)
		}
	}
	exact := dedupeEntities(append(addressed, nameHolders(entities, target)...))
	if len(exact) == 1 {
		return &exact[0], nil
	}
	if len(exact) > 1 {
		return nil, ambiguous(target, exact)
	}

	suffix := make([]orchd.Entity, 0)
	for _, entity := range entities {
		matched := false
		for _, id := range []string{entity.Key, pointerString(entity.PaneId)} {
			if id == "" {
				continue
			}
			short := id
			if index := strings.LastIndex(id, ":"); index >= 0 {
				short = id[index+1:]
			}
			if id == target || strings.HasSuffix(id, ":"+target) || strings.HasPrefix(short, target) || strings.HasSuffix(id, target) {
				matched = true
				break
			}
		}
		if matched {
			suffix = append(suffix, entity)
		}
	}
	suffix = dedupeEntities(suffix)
	if len(suffix) == 1 {
		return &suffix[0], nil
	}
	if len(suffix) > 1 {
		return nil, ambiguous(target, suffix)
	}

	byAgent := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if entity.Agent != nil && *entity.Agent == target {
			byAgent = append(byAgent, entity)
		}
	}
	byAgent = dedupeEntities(byAgent)
	if len(byAgent) == 1 {
		return &byAgent[0], nil
	}
	if len(byAgent) > 1 {
		return nil, ambiguous(target, byAgent)
	}
	return nil, nil
}

// ResolveOptions controls whether resolution crosses the caller's space wall.
type ResolveOptions struct {
	All        bool
	CrossSpace bool
}

// ResolveTargetFor resolves a target within the caller's space unless explicitly unscoped.
func ResolveTargetFor(ctx context.Context, root types.OrchDir, db *store.Store, book *presence.Book, settings types.OrchSettings, census *Census, credential orchd.Caller, target string, opts *ResolveOptions) (orchd.Entity, error) {
	everything, err := BuildEntities(ctx, root, db, book, settings, census)
	if err != nil {
		return orchd.Entity{}, err
	}
	crossSpace := opts != nil && opts.CrossSpace
	crossWall := crossSpace || (opts != nil && opts.All)
	pool, err := ScopeEntitiesToSpaceFor(ctx, db, credential, everything, crossWall)
	if err != nil {
		return orchd.Entity{}, err
	}
	match, err := matchInPool(pool, target)
	if err != nil {
		return orchd.Entity{}, err
	}
	if match != nil {
		allowed, err := CallerMayResolveFor(ctx, db, credential, *match)
		if err != nil {
			return orchd.Entity{}, err
		}
		if allowed {
			return *match, nil
		}
		return orchd.Entity{}, RefuseForeignTarget(target)
	}
	if !crossWall {
		return orchd.Entity{}, refuseBehindWall(ctx, db, credential, everything, target)
	}
	return orchd.Entity{}, RefuseForeignTarget(target)
}

func refuseBehindWall(ctx context.Context, db *store.Store, credential orchd.Caller, everything []orchd.Entity, target string) error {
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return err
	}
	if kind != types.CallerKindOperator {
		return RefuseForeignTarget(target)
	}
	foreign, err := matchInPool(everything, target)
	if err != nil {
		return err
	}
	if foreign != nil {
		self, err := selfid.SelfIdentityOf(ctx, db, credential)
		if err != nil {
			return err
		}
		var ownKey *string
		if self != nil {
			ownKey = &self.ID
		}
		decision, err := authority.CheckWall(ctx, db, ownKey, &foreign.Key, false)
		if err != nil {
			return err
		}
		if !decision.Allowed {
			if decision.Reason != nil {
				return refusal.Die(*decision.Reason)
			}
			return refusal.Die("space-wall denied the write")
		}
	}
	return RefuseForeignTarget(target)
}

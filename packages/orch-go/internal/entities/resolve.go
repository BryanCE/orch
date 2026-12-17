package entities

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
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
		if entity.TabLabel.Set && entity.TabLabel.Value != "" {
			parts = append(parts, entity.TabLabel.Value)
		}
		if entity.Agent.Set && entity.Agent.Value != "" {
			parts = append(parts, entity.Agent.Value)
		}
		detail := strings.Join(parts, " ")
		candidates = append(candidates, types.AmbiguousCandidate{Key: entity.Key, Name: entity.Name, Detail: orchd.NonEmpty(detail)})
	}
	return refusal.AmbiguousTargetRefusal(target, candidates)
}

func pointerString(value orchd.Optional[string]) string {
	if !value.Set {
		return ""
	}
	return value.Value
}

func stillRunning(entity orchd.Entity) bool {
	return !entity.Ended && (entity.Presence == nil || types.NotDead(entity.Presence))
}

// callerMayResolveFor reports whether the caller is an operator or currently holds the entity's lease.
func callerMayResolveFor(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, entity orchd.Entity) (bool, error) {
	kind, err := authority.CallerKindOf(ctx, thisHost, db, credential)
	if err != nil {
		return false, err
	}
	if kind == orchd.CallerKindOperator {
		return true, nil
	}
	caller, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
	if err != nil || caller == nil {
		return false, err
	}
	holds, err := db.HoldsLease(ctx, types.AgentId(entity.Key), string(caller.ID))
	if err != nil {
		return false, nil
	}
	return holds, nil
}

// refuseForeignTarget refuses a target that does not match an entity.
func refuseForeignTarget(target string) error {
	return refusal.Die("No target matches \"" + target + "\". Run 'orch status' to list agents.")
}

// RequireCallerMayResolve refuses a key the caller may not resolve, with the refusal a missing target gets.
func RequireCallerMayResolve(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, key string) error {
	allowed, err := callerMayResolveFor(ctx, thisHost, db, credential, orchd.Entity{Key: key})
	if err != nil {
		return err
	}
	if !allowed {
		return refuseForeignTarget(key)
	}
	return nil
}

func nameHolders(entities []orchd.Entity, localTarget string) []orchd.Entity {
	named := make([]orchd.Entity, 0)
	running := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if !entity.Name.Set || entity.Name.Value != localTarget {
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
	exact := dedupeEntities(append(addressedEntities(entities, target), nameHolders(entities, target)...))
	if match, err := singleEntityMatch(target, exact); match != nil || err != nil {
		return match, err
	}
	suffix := dedupeEntities(suffixEntityMatches(entities, target))
	if match, err := singleEntityMatch(target, suffix); match != nil || err != nil {
		return match, err
	}
	byAgent := dedupeEntities(agentEntityMatches(entities, target))
	return singleEntityMatch(target, byAgent)
}

// addressedEntities are the entities whose key or pane handle is exactly target.
func addressedEntities(entities []orchd.Entity, target string) []orchd.Entity {
	addressed := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if entity.Key == target || (entity.PaneId.Set && entity.PaneId.Value == target) {
			addressed = append(addressed, entity)
		}
	}
	return addressed
}

// suffixEntityMatches are the entities whose key or pane handle names target by its end or its start.
func suffixEntityMatches(entities []orchd.Entity, target string) []orchd.Entity {
	suffix := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if entityAddressMatchesSuffix(entity, target) {
			suffix = append(suffix, entity)
		}
	}
	return suffix
}

// entityAddressMatchesSuffix reports whether the entity's key or pane handle matches target by suffix.
func entityAddressMatchesSuffix(entity orchd.Entity, target string) bool {
	return slices.ContainsFunc([]string{entity.Key, pointerString(entity.PaneId)}, func(id string) bool { return idMatchesSuffix(id, target) })
}

// idMatchesSuffix reports whether id is target, ends with it, or starts with it after its last ":".
func idMatchesSuffix(id string, target string) bool {
	if id == "" {
		return false
	}
	short := id
	if index := strings.LastIndex(id, ":"); index >= 0 {
		short = id[index+1:]
	}
	return id == target || strings.HasSuffix(id, ":"+target) || strings.HasPrefix(short, target) || strings.HasSuffix(id, target)
}

// agentEntityMatches are the entities whose agent id is target.
func agentEntityMatches(entities []orchd.Entity, target string) []orchd.Entity {
	byAgent := make([]orchd.Entity, 0)
	for _, entity := range entities {
		if entity.Agent.Set && entity.Agent.Value == target {
			byAgent = append(byAgent, entity)
		}
	}
	return byAgent
}

// singleEntityMatch is the only entity in matches, nil when there are none, and an ambiguity error when
// there are several.
func singleEntityMatch(target string, matches []orchd.Entity) (*orchd.Entity, error) {
	if len(matches) == 1 {
		return &matches[0], nil
	}
	if len(matches) > 1 {
		return nil, ambiguous(target, matches)
	}
	return nil, nil
}

// ResolveOptions controls whether resolution crosses the caller's space wall.
type ResolveOptions struct {
	All        bool
	CrossSpace bool
}

// ResolveTargetFor resolves a target within the caller's space unless explicitly unscoped.
func ResolveTargetFor(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, settings types.OrchSettings, census *Census, credential orchd.Caller, target string, opts *ResolveOptions) (orchd.Entity, error) {
	everything, err := BuildEntities(ctx, thisHost, db, book, settings, census)
	if err != nil {
		return orchd.Entity{}, err
	}
	crossSpace := opts != nil && opts.CrossSpace
	crossWall := crossSpace || (opts != nil && opts.All)
	pool, err := scopeEntitiesToSpaceFor(ctx, thisHost, db, credential, everything, crossWall)
	if err != nil {
		return orchd.Entity{}, err
	}
	match, err := matchInPool(pool, target)
	if err != nil {
		return orchd.Entity{}, err
	}
	if match != nil {
		allowed, err := callerMayResolveFor(ctx, thisHost, db, credential, *match)
		if err != nil {
			return orchd.Entity{}, err
		}
		if allowed {
			return *match, nil
		}
		return orchd.Entity{}, refuseForeignTarget(target)
	}
	if !crossWall {
		return orchd.Entity{}, refuseBehindWall(ctx, thisHost, db, credential, everything, target)
	}
	return orchd.Entity{}, refuseForeignTarget(target)
}

func refuseBehindWall(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, everything []orchd.Entity, target string) error {
	kind, err := authority.CallerKindOf(ctx, thisHost, db, credential)
	if err != nil {
		return err
	}
	if kind != orchd.CallerKindOperator {
		return refuseForeignTarget(target)
	}
	foreign, err := matchInPool(everything, target)
	if err != nil {
		return err
	}
	if foreign != nil {
		self, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
		if err != nil {
			return err
		}
		var ownKey string
		if self != nil {
			ownKey = string(self.ID)
		}
		err = authority.SpaceWall(ctx, thisHost, db, ownKey, foreign.Key, false)
		if errors.Is(err, authority.ErrWalled) {
			return refusal.Die(err.Error())
		}
		if err != nil {
			return err
		}
	}
	return refuseForeignTarget(target)
}

// Package shared contains helpers shared by the CLI and orchd.
package shared

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// SpaceLookup resolves an id to its space.
type SpaceLookup func(id *string) *string

// SpaceOfIn answers an agent's space from a fleet already in hand.
func SpaceOfIn(views map[string]orchd.AgentView) SpaceLookup {
	return func(id *string) *string {
		if id == nil {
			return nil
		}
		view, ok := views[*id]
		if !ok || view.Environment.Space == nil {
			return nil
		}
		return view.Environment.Space
	}
}

// SpaceName returns the name the settings give a space id, or the id itself when it has none.
func SpaceName(id *string, names map[string]string) *string {
	if id == nil {
		return nil
	}
	if name := names[*id]; name != "" {
		return &name
	}
	return id
}

// SameSpace matches only when both keys carry the same space.
func SameSpace(a, b *string) bool { return a != nil && b != nil && *a == *b }

// WithinSpaceCeiling checks whether an agent fits within a listing's space ceiling.
func WithinSpaceCeiling(agentSpace *string, ceiling *string) bool {
	return ceiling == nil || SameSpace(agentSpace, ceiling)
}

// ScopeToSpace scopes items to the caller's space unless explicitly unscoped.
func ScopeToSpace[T any](spaceOfKey SpaceLookup, items []T, keyOf func(T) *string, currentSpace *string, all bool) []T {
	if all || currentSpace == nil {
		return items
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		if SameSpace(spaceOfKey(keyOf(item)), currentSpace) {
			out = append(out, item)
		}
	}
	return out
}

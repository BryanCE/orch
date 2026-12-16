// Package shared contains helpers shared by the CLI and orchd.
package shared

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// spaceLookup resolves an id to its space.
type spaceLookup func(id *string) *string

// SpaceOfIn answers an agent's space from a fleet already in hand.
func SpaceOfIn(views map[string]orchd.AgentView) spaceLookup {
	return func(id *string) *string {
		if id == nil {
			return nil
		}
		view, ok := views[*id]
		if !ok || !view.Environment.Space.Set {
			return nil
		}
		return view.Environment.Space.Pointer()
	}
}

// SpaceName returns the name the settings give a space id, or the id itself when it has none.
func SpaceName(id orchd.Optional[string], names map[string]string) orchd.Optional[string] {
	if name := names[id.Value]; id.Set && name != "" {
		return orchd.Some(name)
	}
	return id
}

// SameSpace matches only when both keys carry the same space.
func SameSpace(a, b orchd.Optional[string]) bool { return a.Set && b.Set && a.Value == b.Value }

// WithinSpaceCeiling checks whether an agent fits within a listing's space ceiling.
func WithinSpaceCeiling(agentSpace string, ceiling orchd.Optional[string]) bool {
	return !ceiling.Set || ceiling.Value == agentSpace
}

// ScopeToSpace scopes items to the caller's space unless explicitly unscoped.
func ScopeToSpace[T any](spaceOfKey spaceLookup, items []T, keyOf func(T) *string, currentSpace orchd.Optional[string], all bool) []T {
	if all || !currentSpace.Set {
		return items
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		if SameSpace(orchd.OfPointer(spaceOfKey(keyOf(item))), currentSpace) {
			out = append(out, item)
		}
	}
	return out
}

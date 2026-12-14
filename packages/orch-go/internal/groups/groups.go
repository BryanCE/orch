// Package groups finds a plexer group by what a caller typed.
package groups

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// GroupsNamed returns every exact id or label match, else every case-insensitive label match.
func GroupsNamed(groups []orchd.BackendGroup, target string) []orchd.BackendGroup {
	exact := make([]orchd.BackendGroup, 0)
	for _, group := range groups {
		if group.Id == target || group.Label != nil && *group.Label == target {
			exact = append(exact, group)
		}
	}
	if len(exact) != 0 {
		return exact
	}
	folded := make([]orchd.BackendGroup, 0)
	for _, group := range groups {
		label := ""
		if group.Label != nil {
			label = *group.Label
		}
		if strings.ToLower(label) == strings.ToLower(target) {
			folded = append(folded, group)
		}
	}
	return folded
}

// AmbiguousGroups is each group a target named, as an ambiguity candidate under its label, else its id.
func AmbiguousGroups(candidates []orchd.BackendGroup) []types.AmbiguousCandidate {
	ambiguous := make([]types.AmbiguousCandidate, 0, len(candidates))
	for _, group := range candidates {
		name := group.Id
		if group.Label != nil {
			name = *group.Label
		}
		ambiguous = append(ambiguous, types.AmbiguousCandidate{Key: group.Id, Name: &name})
	}
	return ambiguous
}

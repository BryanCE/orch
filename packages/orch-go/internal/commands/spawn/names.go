// Package spawn validates the names assigned at agent creation.
package spawn

import (
	"fmt"
	"regexp"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

var countPattern = regexp.MustCompile(`^\d+$`)

// ResolveSpawnNames validates that each newly-created agent has a unique explicit name.
func ResolveSpawnNames(at cli.CommandAt, positional []string) ([]string, error) {
	if len(positional) == 0 {
		return nil, cli.UsageErrorFor(at.Command, at.Path, stringPointer("every agent must be named at creation; naming is part of creating it."))
	}
	for _, candidate := range positional {
		if countPattern.MatchString(candidate) {
			return nil, cli.UsageErrorFor(at.Command, at.Path, stringPointer(fmt.Sprintf("%q is a count, not a name; give one name per agent.", candidate)))
		}
	}
	seen := make(map[string]struct{}, len(positional))
	for _, candidate := range positional {
		if _, ok := seen[candidate]; ok {
			return nil, cli.UsageErrorFor(at.Command, at.Path, stringPointer(fmt.Sprintf("duplicate name %q; every agent needs its own name.", candidate)))
		}
		seen[candidate] = struct{}{}
	}
	for _, candidate := range positional {
		if err := policy.AssertValidAgentName(candidate); err != nil {
			return nil, cli.UsageErrorFor(at.Command, at.Path, stringPointer(err.Error()))
		}
	}
	return append([]string{}, positional...), nil
}

func stringPointer(value string) *string { return &value }

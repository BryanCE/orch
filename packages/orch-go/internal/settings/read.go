package settings

import (
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AllowedModelPatterns returns settings model-allowlist patterns, empty when the user set none.
func AllowedModelPatterns(settings types.OrchSettings, harness types.AdapterId) []string {
	patterns := settings.Models.Allowed[harness]
	recorded, ok := settings.Defaults.Models[harness]
	if !ok {
		return append([]string{}, patterns...)
	}
	return AllowlistWithDefault(patterns, &recorded)
}

// AllowlistWithDefault adds the harness's default model to an allowlist that excludes it.
func AllowlistWithDefault(patterns []string, recorded *string) []string {
	if recorded == nil || len(patterns) == 0 {
		return append([]string{}, patterns...)
	}
	bare := policy.SplitThinkingSuffix(*recorded).Bare
	if MatchesModelPattern(patterns, bare) {
		return append([]string{}, patterns...)
	}
	return append(append([]string{}, patterns...), bare)
}

// MatchesModelPattern reports whether one of the allowlist patterns matches the bare model.
func MatchesModelPattern(patterns []string, bareModel string) bool {
	for _, pattern := range patterns {
		glob := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, `.*`)
		matched, err := regexp.MatchString("^"+glob+"$", bareModel)
		if err == nil && matched {
			return true
		}
	}
	return false
}

package placement

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ModelNames returns every name a harness gives one model.
func ModelNames(model orchd.HarnessModel) []string {
	if model.Resolved == "" {
		return []string{model.Spec}
	}
	return []string{model.Spec, model.Resolved}
}

// IsAllowedModel reports whether the model passes its harness allowlist under any of its names.
func IsAllowedModel(config types.OrchSettings, harness types.AdapterId, model orchd.HarnessModel) bool {
	patterns := settings.AllowedModelPatterns(config, harness)
	if len(patterns) == 0 {
		return true
	}
	for _, name := range ModelNames(model) {
		if settings.MatchesModelPattern(patterns, name) {
			return true
		}
	}
	return false
}

// modelExpansion is the result of expanding a short model name against a harness catalogue.
type modelExpansion struct {
	Kind       string                 `json:"kind"`
	Spec       orchd.Optional[string] `json:"spec,omitzero"`
	From       orchd.Optional[string] `json:"from,omitzero"`
	Candidates []string               `json:"candidates,omitempty"`
}

// expandModelSpec expands a short model name to the one listed, allowed spec that contains it.
func expandModelSpec(config types.OrchSettings, harness types.AdapterId, offered []orchd.HarnessModel, bare string) modelExpansion {
	if len(offered) == 0 {
		return modelExpansion{Kind: "listed", Spec: orchd.Some(bare)}
	}
	for _, model := range offered {
		if model.Spec == bare {
			return modelExpansion{Kind: "listed", Spec: orchd.Some(bare)}
		}
	}
	allowed := make([]orchd.HarnessModel, 0, len(offered))
	for _, model := range offered {
		if IsAllowedModel(config, harness, model) {
			allowed = append(allowed, model)
		}
	}
	return expansionOf(bare, matchingModels(allowed, bare))
}

// matchingModels are the models with bare as one of their names, else those with a name that
// contains it, ignoring case.
func matchingModels(allowed []orchd.HarnessModel, bare string) []orchd.HarnessModel {
	exact := make([]orchd.HarnessModel, 0)
	for _, model := range allowed {
		if has(ModelNames(model), bare) {
			exact = append(exact, model)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	needle := strings.ToLower(bare)
	for _, model := range allowed {
		if slices.ContainsFunc(ModelNames(model), func(name string) bool { return strings.Contains(strings.ToLower(name), needle) }) {
			exact = append(exact, model)
		}
	}
	return exact
}

// expansionOf says what bare expands to, given the models that match it.
func expansionOf(bare string, matching []orchd.HarnessModel) modelExpansion {
	candidates := make([]string, len(matching))
	for i, model := range matching {
		candidates[i] = model.Spec
	}
	switch len(candidates) {
	case 0:
		return modelExpansion{Kind: "unlisted", From: orchd.Some(bare)}
	case 1:
		return modelExpansion{Kind: "expanded", Spec: orchd.Some(candidates[0]), From: orchd.Some(bare)}
	default:
		sort.Strings(candidates)
		return modelExpansion{Kind: "ambiguous", From: orchd.Some(bare), Candidates: candidates}
	}
}

func nearestOffered(offered []orchd.HarnessModel, bare string) []string {
	needle := strings.ToLower(bare)
	near := make([]string, 0)
	for _, model := range offered {
		if strings.Contains(strings.ToLower(model.Spec), needle) {
			near = append(near, model.Spec)
		}
	}
	if len(near) == 0 {
		for _, model := range offered {
			near = append(near, model.Spec)
		}
	}
	if len(near) > 5 {
		near = near[:5]
	}
	return near
}

func correctedSpecHint(harness types.AdapterId, candidates []string) string {
	if len(candidates) == 0 {
		return fmt.Sprintf("run: orch models --harness %s", harness)
	}
	levels := make([]string, 0, len(orchd.ThinkingLevelValues))
	for _, level := range orchd.ThinkingLevelValues {
		levels = append(levels, string(level))
	}
	return fmt.Sprintf("try: --model %s[:%s] — full list: orch models --harness %s", candidates[0], strings.Join(levels, "|"), harness)
}

// AssertModelListed rejects a model the harness does not list.
func AssertModelListed(harness types.AdapterId, offered []orchd.HarnessModel, model string) error {
	if len(offered) == 0 {
		return nil
	}
	bare := policy.SplitThinkingSuffix(model).Bare
	for _, candidate := range offered {
		if candidate.Spec == bare {
			return nil
		}
	}
	near := nearestOffered(offered, bare)
	return fmt.Errorf("%s does not list model %s; it offers %s. %s", harness, bare, strings.Join(near, ", "), correctedSpecHint(harness, near))
}

func allowlistRefusal(config types.OrchSettings, harness types.AdapterId, offered []orchd.HarnessModel, lead string) error {
	permitted := make([]string, 0)
	for _, candidate := range offered {
		if IsAllowedModel(config, harness, candidate) {
			permitted = append(permitted, candidate.Spec)
		}
	}
	patterns := settings.AllowedModelPatterns(config, harness)
	return fmt.Errorf("%s models.allowed.%s (%s); %s", lead, harness, strings.Join(patterns, ", "), correctedSpecHint(harness, permitted))
}

// AdmitModel admits a model for launch or pin and returns the spec the harness receives.
func AdmitModel(config types.OrchSettings, adapter types.AgentAdapter, catalogue types.ModelCatalogue, model string) (string, error) {
	offered := adapter.Models.ListModels(catalogue)
	split := policy.SplitThinkingSuffix(model)
	bare := split.Bare
	expansion := expandModelSpec(config, adapter.Id, offered, bare)
	if err := refuseExpansion(config, adapter.Id, offered, bare, expansion); err != nil {
		return "", err
	}
	spec := bare
	if expansion.Kind != "unlisted" && expansion.Spec.Set {
		spec = expansion.Spec.Value
	}
	if err := AssertModelListed(adapter.Id, offered, spec); err != nil {
		return "", err
	}
	if err := requireAllowed(config, adapter.Id, offered, spec); err != nil {
		return "", err
	}
	var thinking orchd.Optional[string]
	if split.Thinking.Set {
		thinking = orchd.Some(string(split.Thinking.Value))
	}
	return policy.ModelSpec(spec, thinking), nil
}

// refuseExpansion explains why bare cannot launch: it names several models, or only models the
// allowlist excludes.
func refuseExpansion(config types.OrchSettings, harness types.AdapterId, offered []orchd.HarnessModel, bare string, expansion modelExpansion) error {
	if expansion.Kind == "ambiguous" {
		return fmt.Errorf("model %s matches several %s models (%s); name one. %s", bare, harness, strings.Join(expansion.Candidates, ", "), correctedSpecHint(harness, expansion.Candidates))
	}
	if expansion.Kind != "unlisted" {
		return nil
	}
	excluded := make([]string, 0)
	for _, spec := range nearestOffered(offered, bare) {
		if strings.Contains(strings.ToLower(spec), strings.ToLower(bare)) {
			excluded = append(excluded, spec)
		}
	}
	if len(excluded) == 0 {
		return nil
	}
	return allowlistRefusal(config, harness, offered, fmt.Sprintf("model %s matches only %s, none in", bare, strings.Join(excluded, ", ")))
}

// requireAllowed refuses a listed spec the allowlist excludes; a harness that lists nothing allows any.
func requireAllowed(config types.OrchSettings, harness types.AdapterId, offered []orchd.HarnessModel, spec string) error {
	if len(offered) == 0 {
		return nil
	}
	index := slices.IndexFunc(offered, func(candidate orchd.HarnessModel) bool { return candidate.Spec == spec })
	if index >= 0 && IsAllowedModel(config, harness, offered[index]) {
		return nil
	}
	return allowlistRefusal(config, harness, offered, fmt.Sprintf("model %s is not in", spec))
}

func has(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func stringPointer(value string) *string { return &value }

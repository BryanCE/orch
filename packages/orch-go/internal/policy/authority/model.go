package authority

import (
	"fmt"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ModelNames returns every name a harness gives one model.
func ModelNames(model orchd.HarnessModel) []string {
	if model.Resolved == nil {
		return []string{model.Spec}
	}
	return []string{model.Spec, *model.Resolved}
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

// ModelExpansion is the result of expanding a short model name against a harness catalogue.
type ModelExpansion struct {
	Kind       string   `json:"kind"`
	Spec       *string  `json:"spec,omitempty"`
	From       *string  `json:"from,omitempty"`
	Candidates []string `json:"candidates,omitempty"`
}

// ExpandModelSpec expands a short model name to the one listed, allowed spec that contains it.
func ExpandModelSpec(config types.OrchSettings, harness types.AdapterId, offered []orchd.HarnessModel, bare string) ModelExpansion {
	if len(offered) == 0 {
		return ModelExpansion{Kind: "listed", Spec: stringPointer(bare)}
	}
	for _, model := range offered {
		if model.Spec == bare {
			return ModelExpansion{Kind: "listed", Spec: stringPointer(bare)}
		}
	}
	allowed := make([]orchd.HarnessModel, 0, len(offered))
	for _, model := range offered {
		if IsAllowedModel(config, harness, model) {
			allowed = append(allowed, model)
		}
	}
	exact := make([]orchd.HarnessModel, 0)
	for _, model := range allowed {
		if has(ModelNames(model), bare) {
			exact = append(exact, model)
		}
	}
	matching := exact
	if len(exact) == 0 {
		needle := strings.ToLower(bare)
		for _, model := range allowed {
			for _, name := range ModelNames(model) {
				if strings.Contains(strings.ToLower(name), needle) {
					matching = append(matching, model)
					break
				}
			}
		}
	}
	candidates := make([]string, len(matching))
	for i, model := range matching {
		candidates[i] = model.Spec
	}
	if len(candidates) > 1 {
		sort.Strings(candidates)
		from := bare
		return ModelExpansion{Kind: "ambiguous", From: &from, Candidates: candidates}
	}
	if len(candidates) == 1 {
		from, spec := bare, candidates[0]
		return ModelExpansion{Kind: "expanded", Spec: &spec, From: &from}
	}
	from := bare
	return ModelExpansion{Kind: "unlisted", From: &from}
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
	return fmt.Sprintf("try: --model %s[:%s] — full list: orch models --harness %s", candidates[0], strings.Join(thinkingLevelNames(), "|"), harness)
}

func thinkingLevelNames() []string {
	return []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}
}

// AssertModelOffered rejects a model the harness does not list.
func AssertModelOffered(adapter types.AgentAdapter, catalogue types.ModelCatalogue, model string) error {
	return AssertModelListed(adapter.Id, adapter.Models.ListModels(catalogue), model)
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
	expansion := ExpandModelSpec(config, adapter.Id, offered, bare)
	if expansion.Kind == "ambiguous" {
		return "", fmt.Errorf("model %s matches several %s models (%s); name one. %s", bare, adapter.Id, strings.Join(expansion.Candidates, ", "), correctedSpecHint(adapter.Id, expansion.Candidates))
	}
	if expansion.Kind == "unlisted" {
		excluded := make([]string, 0)
		for _, spec := range nearestOffered(offered, bare) {
			if strings.Contains(strings.ToLower(spec), strings.ToLower(bare)) {
				excluded = append(excluded, spec)
			}
		}
		if len(excluded) > 0 {
			return "", allowlistRefusal(config, adapter.Id, offered, fmt.Sprintf("model %s matches only %s, none in", bare, strings.Join(excluded, ", ")))
		}
	}
	spec := bare
	if expansion.Kind != "unlisted" && expansion.Spec != nil {
		spec = *expansion.Spec
	}
	if err := AssertModelListed(adapter.Id, offered, spec); err != nil {
		return "", err
	}
	allowed := false
	for _, candidate := range offered {
		if candidate.Spec == spec {
			allowed = IsAllowedModel(config, adapter.Id, candidate)
				break
		}
	}
	if !allowed {
		if len(offered) == 0 {
			allowed = true
		} else {
			return "", allowlistRefusal(config, adapter.Id, offered, fmt.Sprintf("model %s is not in", spec))
		}
	}
	var thinking *string
	if split.Thinking != nil {
		value := string(*split.Thinking)
		thinking = &value
	}
	return policy.ModelSpec(spec, thinking), nil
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

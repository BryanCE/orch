package policy

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// IsThinkingLevel reports whether value is one of orch's thinking levels.
func IsThinkingLevel(value any) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}
	_, ok = thinkingLevels[orchd.ThinkingLevel(text)]
	return ok
}

var thinkingLevels = map[orchd.ThinkingLevel]struct{}{
	orchd.ThinkingLevelOff:     {},
	orchd.ThinkingLevelMinimal: {},
	orchd.ThinkingLevelLow:     {},
	orchd.ThinkingLevelMedium:  {},
	orchd.ThinkingLevelHigh:    {},
	orchd.ThinkingLevelXhigh:   {},
	orchd.ThinkingLevelMax:     {},
}

// SplitThinkingSuffix splits orch's ladder token ("provider/id:medium") into the bare model id and the thinking effort. Only a trailing `:token` whose token is itself a valid thinking level is treated as a suffix — a colon anywhere else stays part of the model id, so a provider whose ids legitimately contain colons is never truncated.
func SplitThinkingSuffix(model string) SplitThinkingSuffixResult {
	colon := strings.LastIndex(model, ":")
	if colon <= 0 {
		return SplitThinkingSuffixResult{Bare: model}
	}
	suffix := model[colon+1:]
	if !IsThinkingLevel(suffix) {
		return SplitThinkingSuffixResult{Bare: model}
	}
	level := orchd.ThinkingLevel(suffix)
	return SplitThinkingSuffixResult{Bare: model[:colon], Thinking: &level}
}

type SplitThinkingSuffixResult struct {
	Bare     string               `json:"bare"`
	Thinking *orchd.ThinkingLevel `json:"thinking,omitempty"`
}

// ModelShort shows the ladder token as a table or a card shows it: the AGENT column names the harness, so the provider prefix is noise.
func ModelShort(model string) string {
	if slash := strings.IndexByte(model, '/'); slash > 0 {
		return model[slash+1:]
	}
	return model
}

// ModelSpec returns the ladder token for a model and its effort: the inverse of `splitThinkingSuffix`.
func ModelSpec(model string, thinking *string) string {
	if thinking == nil || *thinking == "" {
		return model
	}
	return model + ":" + *thinking
}

// ResolveThinking resolves effort at orch's command boundary: explicit flag, then the model spec's suffix, then the per-harness setting, then `defaults.thinking`.
func ResolveThinking(input ThinkingResolutionInput) orchd.ThinkingLevel {
	if IsThinkingLevel(input.Flag) {
		return orchd.ThinkingLevel(input.Flag.(string))
	}
	if IsThinkingLevel(input.ModelSuffix) {
		return orchd.ThinkingLevel(input.ModelSuffix.(string))
	}
	if override, ok := input.Settings.Defaults.ThinkingByHarness[input.Harness]; ok && IsThinkingLevel(override) {
		return orchd.ThinkingLevel(override)
	}
	return input.Settings.Defaults.Thinking
}

type ThinkingResolutionInput struct {
	Flag        any              `json:"flag"`
	ModelSuffix any              `json:"modelSuffix"`
	Harness     string           `json:"harness"`
	Settings    ThinkingSettings `json:"settings"`
}

type ThinkingSettings struct {
	Defaults ThinkingDefaults `json:"defaults"`
}

type ThinkingDefaults struct {
	Thinking          orchd.ThinkingLevel `json:"thinking"`
	ThinkingByHarness map[string]string   `json:"thinking_by_harness"`
}

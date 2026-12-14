package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// NoTuning is an agent nobody has tuned yet: no model, no thinking.
var NoTuning = AgentTuning{}

// AgentTuning is the tuning an agent already holds.
type AgentTuning struct {
	Model    *string `json:"model"`
	Thinking *string `json:"thinking"`
}

// TuningRequest is what a caller may say about the tuning it wants.
type TuningRequest struct {
	Model    *string                 `json:"model"`
	Thinking *string                 `json:"thinking"`
	Pinned   *AgentTuning            `json:"pinned"`
	Harness  orchd.AdapterId         `json:"harness"`
	Settings TuningSettingsContainer `json:"settings"`
}

type TuningSettingsContainer struct {
	Defaults TuningDefaults `json:"defaults"`
}
type TuningDefaults struct {
	Models            map[string]string   `json:"models"`
	Thinking          orchd.ThinkingLevel `json:"thinking"`
	ThinkingByHarness map[string]string   `json:"thinking_by_harness"`
}

// Tuning is a resolved tuning: the bare model id and the effort, never welded.
type Tuning struct {
	Model    string              `json:"model"`
	Thinking orchd.ThinkingLevel `json:"thinking"`
}

// ResolveTuning resolves the tuning a verb applies.
func ResolveTuning(request TuningRequest) *Tuning {
	var pinned *string
	if request.Pinned != nil && request.Pinned.Model != nil && *request.Pinned.Model != "" {
		model := ModelSpec(*request.Pinned.Model, request.Pinned.Thinking)
		pinned = &model
	}
	var requested string
	if request.Model != nil {
		requested = *request.Model
	}
	if requested == "" && pinned != nil {
		requested = *pinned
	}
	if requested == "" {
		requested = request.Settings.Defaults.Models[string(request.Harness)]
	}
	if requested == "" {
		return nil
	}
	split := SplitThinkingSuffix(requested)
	var suffix *string
	if split.Thinking != nil {
		level := string(*split.Thinking)
		suffix = &level
	}
	input := ThinkingResolutionInput{ModelSuffix: suffix, Harness: string(request.Harness), Settings: ThinkingSettings{Defaults: ThinkingDefaults{Thinking: request.Settings.Defaults.Thinking, ThinkingByHarness: request.Settings.Defaults.ThinkingByHarness}}}
	if request.Thinking != nil {
		input.Flag = request.Thinking
	}
	resolved := ResolveThinking(input)
	return &Tuning{Model: split.Bare, Thinking: resolved}
}

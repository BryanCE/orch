package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// NoTuning is an agent nobody has tuned yet: no model, no thinking.
var NoTuning = AgentTuning{}

// AgentTuning is the tuning an agent already holds.
type AgentTuning struct {
	Model    orchd.Optional[string] `json:"model"`
	Thinking orchd.Optional[string] `json:"thinking"`
}

// PinnedTuning is the tuning an agent's view records.
func PinnedTuning(view orchd.AgentView) AgentTuning {
	return AgentTuning{Model: orchd.OfPointer(view.Tuning.Model), Thinking: orchd.OfPointer(view.Tuning.Thinking)}
}

// TuningRequest is what a caller may say about the tuning it wants.
type TuningRequest struct {
	Model    string                  `json:"model"`
	Thinking string                  `json:"thinking"`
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
	requested := request.Model
	if requested == "" && request.Pinned != nil && request.Pinned.Model.Value != "" {
		requested = ModelSpec(request.Pinned.Model.Value, request.Pinned.Thinking)
	}
	if requested == "" {
		requested = request.Settings.Defaults.Models[string(request.Harness)]
	}
	if requested == "" {
		return nil
	}
	split := SplitThinkingSuffix(requested)
	var suffix string
	if split.Thinking.Set {
		suffix = string(split.Thinking.Value)
	}
	input := ThinkingResolutionInput{Flag: request.Thinking, ModelSuffix: suffix, Harness: string(request.Harness), Settings: ThinkingSettings{Defaults: ThinkingDefaults{Thinking: request.Settings.Defaults.Thinking, ThinkingByHarness: request.Settings.Defaults.ThinkingByHarness}}}
	resolved := ResolveThinking(input)
	return &Tuning{Model: split.Bare, Thinking: resolved}
}

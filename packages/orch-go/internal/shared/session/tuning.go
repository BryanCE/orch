package session

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RequestedModel returns the model this command named, or "" when the caller named none.
func RequestedModel(flags types.AgentFlags) orchd.Optional[string] {
	return flags.ModelFlag
}

// ResolveTuningOrDie resolves the one model/effort pair every tuning-aware command applies.
func ResolveTuningOrDie(flags types.AgentFlags, settings types.OrchSettings, harness orchd.AdapterId, pinned *policy.AgentTuning) (policy.Tuning, error) {
	models := make(map[string]string, len(settings.Defaults.Models))
	for id, model := range settings.Defaults.Models {
		models[string(id)] = model
	}
	request := policy.TuningRequest{Model: flags.ModelFlag.Value, Thinking: flags.ThinkingFlag.Value, Pinned: pinned, Harness: harness, Settings: policy.TuningSettingsContainer{Defaults: policy.TuningDefaults{Models: models, Thinking: orchd.ThinkingLevel(settings.Defaults.Thinking), ThinkingByHarness: map[string]string{}}}}
	for id, level := range settings.Defaults.ThinkingByHarness {
		request.Settings.Defaults.ThinkingByHarness[string(id)] = string(level)
	}
	tuning := policy.ResolveTuning(request)
	if tuning == nil {
		return policy.Tuning{}, refusal.Die(fmt.Sprintf("no model selected for %s - pass --model <model[:thinking]>, or record one with: %s", harness, shared.RepickCommand(string(harness))))
	}
	return *tuning, nil
}

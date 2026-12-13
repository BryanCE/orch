package agent

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestResolveRegistryModel(t *testing.T) {
	calls := 0
	got, level, err := ResolveRegistryModel("provider/model:high", func(provider, id string) *ResolvedModel {
		calls++
		if provider == "provider" && id == "model" {
			return &ResolvedModel{Provider: provider, ID: id}
		}
		return nil
	}, types.RetryPolicy{Attempts: 2})
	if err != nil || got.ID != "model" || level == nil || *level != types.ThinkingLevelHigh || calls != 1 {
		t.Fatalf("resolve: %#v %v %v %d", got, level, err, calls)
	}
	_, _, err = ResolveRegistryModel(2, func(string, string) *ResolvedModel { return nil }, types.RetryPolicy{})
	if err == nil || err.Error() != "Model must be a provider/id string" {
		t.Fatalf("bad model: %v", err)
	}
}

func TestModelControlParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/agent/model-control.ts") {
		requested := parity.Arg[any](t, c, 0)
		models := parity.Arg[[]ResolvedModel](t, c, 1)
		find := func(provider, id string) *ResolvedModel {
			for i := range models {
				if models[i].Provider == provider && models[i].ID == id {
					return &models[i]
				}
			}
			return nil
		}
		model, thinking, err := ResolveRegistryModel(requested, find, types.RetryPolicy{Attempts: 1})
		if err != nil {
			parity.Same(t, c, err)
			continue
		}
		result := map[string]any{"model": model}
		if thinking != nil {
			result["thinking"] = *thinking
		}
		parity.Same(t, c, result)
	}
}

func TestCreateModelControlReportsAppliedModel(t *testing.T) {
	level := types.ThinkingLevelHigh
	var outcome types.ControlOutcome
	control := CreateModelControl(ModelControlDeps{
		Find:             func(provider, id string) *ResolvedModel { return &ResolvedModel{Provider: provider, ID: id} },
		SetModel:         func(ResolvedModel) error { return nil },
		GetThinkingLevel: func() *ThinkingLevel { return &level }, SetThinkingLevel: func(value ThinkingLevel) { level = value },
		ReportOutcome: func(value types.ControlOutcome) error { outcome = value; return nil }, RefreshPresence: func() {},
	})
	if err := control.ApplyControlCommand("provider/model:high", "delivery"); err != nil {
		t.Fatal(err)
	}
	if outcome.ID != "delivery" || outcome.Applied == nil || outcome.Applied.Model != "provider/model" {
		t.Fatalf("outcome %#v", outcome)
	}
	control = CreateModelControl(ModelControlDeps{Find: func(string, string) *ResolvedModel { return nil }, SetModel: func(ResolvedModel) error { return errors.New("unused") }, GetThinkingLevel: func() *ThinkingLevel { return nil }, SetThinkingLevel: func(ThinkingLevel) {}, ReportOutcome: func(value types.ControlOutcome) error { outcome = value; return nil }, RefreshPresence: func() {}})
	if err := control.ApplyControlCommand("provider/missing", "bad"); err != nil || outcome.Error == nil {
		t.Fatalf("failure outcome: %#v %v", outcome, err)
	}
}

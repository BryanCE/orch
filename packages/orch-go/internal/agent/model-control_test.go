package agent

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestResolveRegistryModel(t *testing.T) {
	calls := 0
	got, level, err := resolveRegistryModel("provider/model:high", func(provider, id string) *resolvedModel {
		calls++
		if provider == "provider" && id == "model" {
			return &resolvedModel{Provider: provider, ID: id}
		}
		return nil
	}, types.RetryPolicy{Attempts: 2})
	if err != nil || got.ID != "model" || level == nil || *level != types.ThinkingLevelHigh || calls != 1 {
		t.Fatalf("resolve: %#v %v %v %d", got, level, err, calls)
	}
	_, _, err = resolveRegistryModel(2, func(string, string) *resolvedModel { return nil }, types.RetryPolicy{})
	if err == nil || err.Error() != "Model must be a provider/id string" {
		t.Fatalf("bad model: %v", err)
	}
}

func TestModelControlParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/agent/model-control.ts") {
		requested := parity.Arg[any](t, c, 0)
		models := parity.Arg[[]resolvedModel](t, c, 1)
		find := func(provider, id string) *resolvedModel {
			for i := range models {
				if models[i].Provider == provider && models[i].ID == id {
					return &models[i]
				}
			}
			return nil
		}
		model, thinking, err := resolveRegistryModel(requested, find, types.RetryPolicy{Attempts: 1})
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
	control := createModelControl(modelControlDeps{
		Find:             func(provider, id string) *resolvedModel { return &resolvedModel{Provider: provider, ID: id} },
		SetModel:         func(resolvedModel) error { return nil },
		GetThinkingLevel: func() *thinkingLevel { return &level }, SetThinkingLevel: func(value thinkingLevel) { level = value },
		ReportOutcome: func(value types.ControlOutcome) error { outcome = value; return nil }, RefreshPresence: func() {},
	})
	if err := control.ApplyControlCommand("provider/model:high", "delivery"); err != nil {
		t.Fatal(err)
	}
	if outcome.ID != "delivery" || outcome.Applied == nil || outcome.Applied.Model != "provider/model" {
		t.Fatalf("outcome %#v", outcome)
	}
	control = createModelControl(modelControlDeps{Find: func(string, string) *resolvedModel { return nil }, SetModel: func(resolvedModel) error { return errors.New("unused") }, GetThinkingLevel: func() *thinkingLevel { return nil }, SetThinkingLevel: func(thinkingLevel) {}, ReportOutcome: func(value types.ControlOutcome) error { outcome = value; return nil }, RefreshPresence: func() {}})
	if err := control.ApplyControlCommand("provider/missing", "bad"); err != nil || outcome.Error == nil {
		t.Fatalf("failure outcome: %#v %v", outcome, err)
	}
}

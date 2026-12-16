package agent

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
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
	}, types.RetryPolicy{Attempts: 2, Retryable: retry.EachError})
	if err != nil || got.ID != "model" || level == nil || *level != types.ThinkingLevelHigh || calls != 1 {
		t.Fatalf("resolve: %#v %v %v %d", got, level, err, calls)
	}
	_, _, err = resolveRegistryModelJSON(json.RawMessage("2"), func(string, string) *resolvedModel { return nil }, types.RetryPolicy{Retryable: retry.EachError})
	if err == nil || !strings.HasPrefix(err.Error(), "Model must be a provider/id string") {
		t.Fatalf("bad model: %v", err)
	}
}

func TestModelControlParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/agent/model-control.ts") {
		requested := parity.Arg[json.RawMessage](t, c, 0)
		models := parity.Arg[[]resolvedModel](t, c, 1)
		find := func(provider, id string) *resolvedModel {
			for i := range models {
				if models[i].Provider == provider && models[i].ID == id {
					return &models[i]
				}
			}
			return nil
		}
		model, thinking, err := resolveRegistryModelJSON(requested, find, types.RetryPolicy{Attempts: 1, Retryable: retry.EachError})
		if err != nil {
			parity.SameError(t, c, err)
			continue
		}
		result := struct {
			Model    resolvedModel  `json:"model"`
			Thinking *thinkingLevel `json:"thinking,omitempty"`
		}{Model: model, Thinking: thinking}
		parity.Same(t, c, result)
	}
}

func TestCreateModelControlReportsAppliedModel(t *testing.T) {
	level := types.ThinkingLevelHigh
	var outcome orchd.ControlOutcomeBody
	control := createModelControl(
		func(provider, id string) *resolvedModel { return &resolvedModel{Provider: provider, ID: id} },
		func(resolvedModel) error { return nil },
		func() *thinkingLevel { return &level },
		func(value thinkingLevel) { level = value },
		func(value orchd.ControlOutcomeBody) error { outcome = value; return nil },
		func() {},
	)
	if err := control.ApplyControlCommand("provider/model:high", "delivery"); err != nil {
		t.Fatal(err)
	}
	if outcome.Id != "delivery" || outcome.Applied == nil || outcome.Applied.Model != "provider/model" {
		t.Fatalf("outcome %#v", outcome)
	}
	control = createModelControl(
		func(string, string) *resolvedModel { return nil },
		func(resolvedModel) error { return errors.New("unused") },
		func() *thinkingLevel { return nil },
		func(thinkingLevel) {},
		func(value orchd.ControlOutcomeBody) error { outcome = value; return nil },
		func() {},
	)
	if err := control.ApplyControlCommand("provider/missing", "bad"); err != nil || outcome.Error == "" {
		t.Fatalf("failure outcome: %#v %v", outcome, err)
	}
}

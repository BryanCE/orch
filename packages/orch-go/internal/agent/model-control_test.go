package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestResolveRegistryModel(t *testing.T) {
	calls := 0
	got, level, err := agent.ResolveRegistryModel(context.Background(), "provider/model:high", func(provider, id string) *agent.ResolvedModel {
		calls++
		if provider == "provider" && id == "model" {
			return &agent.ResolvedModel{Provider: provider, ID: types.ModelId(id)}
		}
		return nil
	}, types.RetryPolicy{Attempts: 2, Retryable: retry.EachError})
	if err != nil || got.ID != "model" || level == nil || *level != types.ThinkingLevelHigh || calls != 1 {
		t.Fatalf("resolve: %#v %v %v %d", got, level, err, calls)
	}
	_, _, err = agent.ResolveRegistryModelJSON(context.Background(), json.RawMessage("2"), func(string, string) *agent.ResolvedModel { return nil }, types.RetryPolicy{Retryable: retry.EachError})
	if err == nil || !strings.HasPrefix(err.Error(), "Model must be a provider/id string") {
		t.Fatalf("bad model: %v", err)
	}
}

func TestCreateModelControlReportsAppliedModel(t *testing.T) {
	level := types.ThinkingLevelHigh
	var outcome orchd.ControlOutcomeBody
	control := agent.CreateModelControl(
		context.Background(),
		func(provider, id string) *agent.ResolvedModel {
			return &agent.ResolvedModel{Provider: provider, ID: types.ModelId(id)}
		},
		func(agent.ResolvedModel) error { return nil },
		func() *agent.ThinkingLevel { return &level },
		func(value agent.ThinkingLevel) { level = value },
		func(value orchd.ControlOutcomeBody) error { outcome = value; return nil },
		func() {},
	)
	if err := control.ApplyControlCommand("provider/model:high", "delivery"); err != nil {
		t.Fatal(err)
	}
	if outcome.Id != "delivery" || outcome.Applied == nil || outcome.Applied.Model != "provider/model" {
		t.Fatalf("outcome %#v", outcome)
	}
	control = agent.CreateModelControl(
		context.Background(),
		func(string, string) *agent.ResolvedModel { return nil },
		func(agent.ResolvedModel) error { return errors.New("unused") },
		func() *agent.ThinkingLevel { return nil },
		func(agent.ThinkingLevel) {},
		func(value orchd.ControlOutcomeBody) error { outcome = value; return nil },
		func() {},
	)
	if err := control.ApplyControlCommand("provider/missing", "bad"); err != nil || outcome.Error == "" {
		t.Fatalf("failure outcome: %#v %v", outcome, err)
	}
}

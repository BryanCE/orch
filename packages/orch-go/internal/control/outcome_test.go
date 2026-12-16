package control_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAwaitControlOutcomeSettledFromAnotherGoroutine(t *testing.T) {
	prompts := control.NewPrompts()
	report := outcomeReport("goroutine", false)
	go func() {
		prompts.SettleControlOutcome(report)
	}()
	got, err := prompts.AwaitControlOutcome(context.Background(), "goroutine", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if got.Id != report.Id {
		t.Fatalf("got id %q, want %q", got.Id, report.Id)
	}
}

func TestAwaitControlOutcomeTimeout(t *testing.T) {
	prompts := control.NewPrompts()
	_, err := prompts.AwaitControlOutcome(context.Background(), "timeout-test", 3)
	if err == nil || err.Error() != "agent took the model command but reported no outcome within 3ms" {
		t.Fatalf("got %v, want timeout error", err)
	}
}

func outcomeReport(id string, failed bool) types.ControlOutcomeReport {
	model := "provider/model"
	report := types.ControlOutcomeReport{ControlOutcomeBody: orchd.ControlOutcomeBody{Id: id, Command: "model"}, Key: "agent"}
	report.Requested.Model = model
	if failed {
		report.Error = "rejected"
		return report
	}
	report.Applied = &struct {
		Model    string              `json:"model"`
		Thinking orchd.ThinkingLevel `json:"thinking,omitempty"`
	}{Model: model}
	return report
}

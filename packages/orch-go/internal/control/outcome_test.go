package control_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOutcomeParity(t *testing.T) {
	prompts := control.NewPrompts()
	for _, call := range parity.Calls(t, "scripts/parity/control/outcome.ts") {
		switch call.Fn {
		case "settleControlOutcome":
			prompts.SettleControlOutcome(parity.Arg[types.ControlOutcomeReport](t, call, 0))
			parity.Same(t, call, json.RawMessage("null"))
		case "awaitControlOutcome":
			id := parity.Arg[string](t, call, 0)
			timeoutMs := parity.Arg[float64](t, call, 1)
			if id != "timeout" {
				report := outcomeReport(id, id == "failed")
				go func() {
					time.Sleep(time.Millisecond)
					prompts.SettleControlOutcome(report)
				}()
			}
			got, err := prompts.AwaitControlOutcome(context.Background(), id, timeoutMs)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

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

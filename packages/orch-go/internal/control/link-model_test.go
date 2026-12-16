package control_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type linkModelEvents struct {
	applied chan string
	outcome chan orchd.ControlOutcomeBody
	err     chan error
}

func (events linkModelEvents) OnApplied(id types.DeliveryId) { events.applied <- string(id) }
func (events linkModelEvents) OnOutcome(outcome orchd.ControlOutcomeBody) {
	events.outcome <- outcome
	close(events.outcome)
}
func (events linkModelEvents) OnError(err error) { events.err <- err }

func TestLinkModelParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/control/link-model.ts") {
		if call.Fn != "applyLinkModel" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		delivery := parity.Arg[orchd.BridgeDelivery](t, call, 0)
		model := parity.Arg[string](t, call, 1)
		id := delivery.Id
		events := linkModelEvents{applied: make(chan string, 1), outcome: make(chan orchd.ControlOutcomeBody), err: make(chan error, 1)}
		control.ApplyLinkModel(context.Background(), delivery, model, func(_ context.Context, bare string, thinking orchd.Optional[types.ThinkingLevel]) (control.AppliedModel, error) {
			if model == "provider/model:bogus" {
				return control.AppliedModel{}, errors.New("model rejected")
			}
			return control.AppliedModel{Model: bare, Thinking: thinking}, nil
		}, events)
		outcome := <-events.outcome
		if outcome.Id != id || outcome.Command != "model" {
			t.Errorf("unexpected outcome: %+v", outcome)
		}
		if outcome.Error == "" {
			if applied := <-events.applied; applied != id {
				t.Errorf("applied id %q, want %q", applied, id)
			}
		} else if got := <-events.err; got.Error() != outcome.Error {
			t.Errorf("error event %q differs from outcome %q", got, outcome.Error)
		}
		parity.Same(t, call, json.RawMessage("null"))
	}
}

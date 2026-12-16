package control

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AppliedModel is what a link's wire applied: the model, and the thinking level when the harness took it.
type AppliedModel struct {
	Model    string                              `json:"model"`
	Thinking orchd.Optional[orchd.ThinkingLevel] `json:"thinking,omitzero"`
}

// ApplyLinkModel applies model, its thinking suffix split off, through apply, and reports the outcome.
func ApplyLinkModel(ctx context.Context, delivery orchd.BridgeDelivery, model string, apply func(context.Context, string, orchd.Optional[types.ThinkingLevel]) (AppliedModel, error), events types.DeliveryEvents) {
	parts := policy.SplitThinkingSuffix(model)
	var thinking orchd.Optional[types.ThinkingLevel]
	if parts.Thinking.Set {
		thinking = orchd.Some(types.ThinkingLevel(parts.Thinking.Value))
	}
	outcome := orchd.ControlOutcomeBody{Id: delivery.Id, Command: "model"}
	outcome.Requested.Model = model
	go func() {
		applied, err := apply(ctx, parts.Bare, thinking)
		if err == nil {
			events.OnApplied(types.DeliveryId(delivery.Id))
			outcome.Applied = &struct {
				Model    string              `json:"model"`
				Thinking orchd.ThinkingLevel `json:"thinking,omitempty"`
			}{Model: applied.Model, Thinking: applied.Thinking.Value}
			events.OnOutcome(outcome)
			return
		}
		events.OnError(err)
		outcome.Error = err.Error()
		events.OnOutcome(outcome)
	}()
}

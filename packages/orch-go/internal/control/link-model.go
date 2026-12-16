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

// LinkModelEvents receives applied, outcome and error events for a link model change.
type LinkModelEvents interface {
	OnApplied(deliveryID string)
	OnOutcome(outcome types.ControlOutcome)
	OnError(err error)
}

// ApplyLinkModel applies model, its thinking suffix split off, through apply, and reports the outcome.
func ApplyLinkModel(ctx context.Context, delivery orchd.BridgeDelivery, model string, apply func(context.Context, string, orchd.Optional[types.ThinkingLevel]) (AppliedModel, error), events LinkModelEvents) {
	parts := policy.SplitThinkingSuffix(model)
	var thinking orchd.Optional[types.ThinkingLevel]
	if parts.Thinking.Set {
		thinking = orchd.Some(types.ThinkingLevel(parts.Thinking.Value))
	}
	requested := types.ControlRequested{Model: model}
	go func() {
		applied, err := apply(ctx, parts.Bare, thinking)
		if err == nil {
			events.OnApplied(delivery.Id)
			events.OnOutcome(types.ControlOutcome{ID: delivery.Id, Command: "model", Requested: requested, Applied: &types.ControlApplied{Model: applied.Model, Thinking: applied.Thinking}})
			return
		}
		events.OnError(err)
		message := err.Error()
		events.OnOutcome(types.ControlOutcome{ID: delivery.Id, Command: "model", Requested: requested, Error: message})
	}()
}

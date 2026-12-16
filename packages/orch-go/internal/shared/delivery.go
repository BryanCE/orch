package shared

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Delivery is one write and the acknowledgement it received.
type Delivery struct {
	Target string            `json:"target"`
	Name   string            `json:"name"`
	Action DeliveryAction    `json:"action"`
	ID     string            `json:"id"`
	Ack    types.DeliveryAck `json:"ack"`
}

// DeliveryAction is the action sent to an agent.
type DeliveryAction string

const (
	DeliveryActionDispatch DeliveryAction = "dispatch"
	DeliveryActionMessage  DeliveryAction = "message"
	DeliveryActionAnswer   DeliveryAction = "answer"
	DeliveryActionPipe     DeliveryAction = "pipe"
	DeliveryActionTask     DeliveryAction = "task"
)

// Valid reports whether the delivery action is declared.
func (action DeliveryAction) Valid() bool {
	return action == DeliveryActionDispatch || action == DeliveryActionMessage || action == DeliveryActionAnswer || action == DeliveryActionPipe || action == DeliveryActionTask
}

// DeliveryOptions selects the delivery output format.
type DeliveryOptions struct {
	JSON   bool
	Suffix orchd.Optional[string]
}

// deliveryLine formats the human-readable acknowledgement for one delivery.
func deliveryLine(delivery Delivery, suffix string) string {
	write := fmt.Sprintf("(%s %s)", delivery.Action, delivery.ID)
	switch delivery.Ack {
	case types.DeliveryAckSent:
		return fmt.Sprintf("Sent to %s %s: %s sends no receipt, so orch cannot confirm it read it%s", delivery.Name, write, delivery.Name, suffix)
	case types.DeliveryAckQueued:
		return fmt.Sprintf("Queued for %s %s: %s takes it from its outbox; orch monitor shows it start%s", delivery.Name, write, delivery.Name, suffix)
	default:
		return ""
	}
}

// WriteDelivery writes a delivery to out as JSON or as a human-readable line.
func WriteDelivery(out io.Writer, delivery Delivery, options DeliveryOptions) error {
	var line string
	if options.JSON {
		encoded, err := json.Marshal(delivery)
		if err != nil {
			return err
		}
		line = string(encoded)
	} else {
		suffix := ""
		if options.Suffix.Set {
			suffix = options.Suffix.Value
		}
		line = deliveryLine(delivery, suffix)
	}
	_, err := fmt.Fprintln(out, line)
	return err
}

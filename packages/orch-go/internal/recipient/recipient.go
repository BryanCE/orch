// Package recipient builds the canonical display and routing identity for agents.
package recipient

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// RecipientLabel returns the one human-facing spelling of an agent.
func RecipientLabel(recipient types.Recipient) string {
	routing := ""
	if recipient.Harness != nil && *recipient.Harness != "" {
		routing = *recipient.Harness
	}
	if recipient.Multiplexer != nil && *recipient.Multiplexer != "" {
		if routing != "" {
			routing += "/"
		}
		routing += *recipient.Multiplexer
	}
	if routing == "" {
		return recipient.Name
	}
	return routing + ": " + recipient.Name
}

// RecipientFromStatus builds the recipient an agent's own presence record describes.
func RecipientFromStatus(key, space string, status map[string]any) types.Recipient {
	name, hasName := status["label"].(string)
	if !hasName {
		name = notify.AbstractAgentLabel(space, key)
	}
	var harness *string
	if value := util.OptionalString(status["agent"]); value != "" {
		harness = &value
	} else if value, ok := status["agent"].(string); ok {
		harness = &value
	}
	return types.Recipient{Name: name, Harness: harness, Multiplexer: nil, TransportID: key}
}

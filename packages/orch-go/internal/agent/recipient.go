package agent

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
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

// RecipientStatus is the fixed presence data used to describe a recipient.
type RecipientStatus struct {
	Label json.RawMessage `json:"label"`
	Agent json.RawMessage `json:"agent"`
}

// RecipientFromStatus builds the recipient an agent's own presence record describes.
func RecipientFromStatus(key, space string, status RecipientStatus) types.Recipient {
	name, hasName := statusString(status.Label)
	if !hasName {
		name = notify.AbstractAgentLabel(space, key)
	}
	harness, hasHarness := statusString(status.Agent)
	var harnessID *string
	if hasHarness {
		harnessID = &harness
	}
	return types.Recipient{Name: name, Harness: harnessID, Multiplexer: nil, TransportID: key}
}

func statusString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || raw[0] != '"' {
		return "", false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

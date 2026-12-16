package agent

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recipientLabel returns the one human-facing spelling of an agent.
func recipientLabel(recipient types.Recipient) string {
	routing := ""
	if recipient.Harness.Set && recipient.Harness.Value != "" {
		routing = recipient.Harness.Value
	}
	if recipient.Multiplexer.Set && recipient.Multiplexer.Value != "" {
		if routing != "" {
			routing += "/"
		}
		routing += recipient.Multiplexer.Value
	}
	if routing == "" {
		return recipient.Name
	}
	return routing + ": " + recipient.Name
}

// recipientStatus is the fixed presence data used to describe a recipient.
type recipientStatus struct {
	Label json.RawMessage `json:"label"`
	Agent json.RawMessage `json:"agent"`
}

// recipientFromStatus builds the recipient an agent's own presence record describes.
func recipientFromStatus(key types.AgentId, space string, status recipientStatus) types.Recipient {
	name, hasName := statusString(status.Label)
	if !hasName {
		name = notify.AbstractAgentLabel(space, string(key))
	}
	harness, hasHarness := statusString(status.Agent)
	return types.Recipient{Name: name, Harness: orchd.Maybe(harness, hasHarness), TransportID: key}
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

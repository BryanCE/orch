package agent_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRecipientParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/recipient.ts") {
		switch call.Fn {
		case "recipientLabel":
			parity.Same(t, call, agent.RecipientLabel(parity.Arg[types.Recipient](t, call, 0)))
		case "recipientFromStatus":
			parity.Same(t, call, agent.RecipientFromStatus(
				types.AgentId(parity.Arg[string](t, call, 0)),
				parity.Arg[string](t, call, 1),
				parity.Arg[agent.RecipientStatus](t, call, 2),
			))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

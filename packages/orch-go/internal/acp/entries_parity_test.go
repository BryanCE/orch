package acp

import (
	"testing"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEntriesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/acp/entries.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "outcomeOf":
				stop := parity.Arg[acpgo.StopReason](t, call, 0)
				parity.Same(t, call, OutcomeOf(stop))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

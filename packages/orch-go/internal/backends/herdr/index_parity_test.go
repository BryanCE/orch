package herdr_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHerdrBlockedEventParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "HERDR_BLOCKED_EVENT":
				parity.Same(t, call, herdr.HerdrBlockedEvent)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

package herdr_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHerdrCliParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/cli.ts") {
		switch call.Fn {
		case "GONE_HANDLE_CODES":
			parity.Same(t, call, []string{"agent_not_found", "pane_not_found"})
		case "HERDR_INPUT_RETRY":
			parity.Same(t, call, *herdr.InputRetry())
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

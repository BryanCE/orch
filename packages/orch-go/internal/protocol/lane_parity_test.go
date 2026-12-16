package protocol_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestLaneParity checks protocol.ParseLane against the LANE schema.
func TestLaneParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/lane.ts") {
		switch call.Fn {
		case "parseLane":
			lane, ok := protocol.ParseLane(parity.Arg[string](t, call, 0))
			if !ok {
				parity.Same(t, call, map[string]any{"ok": false})
				continue
			}
			parity.Same(t, call, map[string]any{"ok": true, "lane": string(lane)})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

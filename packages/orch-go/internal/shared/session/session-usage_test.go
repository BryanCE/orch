package session

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestSessionUsageParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/session-usage.ts") {
		switch c.Fn {
		case "isSessionUsage":
			parity.Same(t, c, IsSessionUsage(parity.Arg[json.RawMessage](t, c, 0)))
		case "sessionUsageCost":
			var u types.SessionUsage
			b, _ := json.Marshal(parity.Arg[map[string]any](t, c, 0))
			_ = json.Unmarshal(b, &u)
			parity.Same(t, c, SessionUsageCost(u))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

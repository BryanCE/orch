package session_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestSessionUsageParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/session-usage.ts") {
		switch c.Fn {
		case "isSessionUsage":
			parity.Same(t, c, session.IsSessionUsage(parity.Arg[json.RawMessage](t, c, 0)))
		case "sessionUsageCost":
			var u types.SessionUsage
			b, err := json.Marshal(parity.Arg[map[string]any](t, c, 0))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &u); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, session.SessionUsageCost(u))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

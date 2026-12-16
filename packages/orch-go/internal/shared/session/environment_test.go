package session_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"testing"
)

func TestEnvironmentParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/environment.ts") {
		switch c.Fn {
		case "isBlockedSignal":
			_, ok := session.ParseBlockedSignal(parity.Arg[json.RawMessage](t, c, 0))
			parity.Same(t, c, ok)
		case "environmentStamp":
			var e session.EnvironmentRoles
			b, err := json.Marshal(parity.Arg[map[string]any](t, c, 0))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &e); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, session.EnvironmentStamp(e))
		case "agentEnvironment":
			raw := parity.Arg[string](t, c, 0)
			parity.Same(t, c, session.AgentEnvironment(func(string) string { return raw }))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

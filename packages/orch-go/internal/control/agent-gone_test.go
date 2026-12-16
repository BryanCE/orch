package control

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type goneView struct {
	Target  string `json:"target"`
	Message string `json:"message"`
	Name    string `json:"name"`
}

func TestAgentGoneParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/control/agent-gone.ts") {
		switch call.Fn {
		case "agentGoneError":
			value := parity.Arg[map[string]any](t, call, 0)
			var target string
			switch held := value["target"].(type) {
			case string:
				target = held
			default:
				t.Fatal("agentGoneError target is not a string")
			}
			gone := NewAgentGoneError(target, "closed")
			parity.Same(t, call, goneView{Target: gone.Target, Message: gone.Error(), Name: "AgentGoneError"})
		case "isAgentGone":
			value := parity.Arg[any](t, call, 0)
			var err error
			if fields, ok := value.(map[string]any); ok {
				if target, exists := fields["target"].(string); exists {
					err = NewAgentGoneError(target, "closed")
				}
			}
			parity.Same(t, call, IsAgentGone(err))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

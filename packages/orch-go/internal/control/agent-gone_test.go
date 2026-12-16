package control_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
			gone := control.NewAgentGoneError(target, "closed")
			parity.Same(t, call, goneView{Target: gone.Target, Message: gone.Error(), Name: "AgentGoneError"})
		case "isAgentGone":
			var fields struct {
				Target orchd.Optional[string] `json:"target"`
			}
			var err error
			if json.Unmarshal(parity.Arg[json.RawMessage](t, call, 0), &fields) == nil && fields.Target.Set {
				err = control.NewAgentGoneError(fields.Target.Value, "closed")
			}
			parity.Same(t, call, control.IsAgentGone(err))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

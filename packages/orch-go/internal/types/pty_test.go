package types

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestPtyParity(t *testing.T) {
	for _, c := range parity.LiveCalls(t, "scripts/parity/types/pty.ts") {
		switch c.Fn {
		case "heldId":
			var shape struct {
				Kind  string     `json:"kind"`
				Agent *HereAgent `json:"agent"`
				ID    *string    `json:"id"`
			}
			if err := json.Unmarshal(c.Args[0], &shape); err != nil {
				t.Fatal(err)
			}
			var terminal HeldTerminal
			if shape.Kind == "agent" {
				terminal = AgentHeldTerminal{Agent: *shape.Agent}
			} else {
				terminal = LoginHeldTerminal{ID: *shape.ID}
			}
			parity.Same(t, c, terminal.HeldId())
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

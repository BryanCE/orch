package agentstate

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent-state.ts") {
		value := parity.Arg[string](t, call, 0)
		switch call.Fn {
		case "isTurnState":
			parity.Same(t, call, IsTurnState(value))
		case "isRunEndState":
			parity.Same(t, call, IsRunEndState(value))
		case "isAgentState":
			parity.Same(t, call, IsAgentState(value))
		case "agentStateFrom":
			parity.Same(t, call, AgentStateFrom(value))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

func TestAgentStateFromUsesGeneratedEnum(t *testing.T) {
	if got := AgentStateFrom("idle"); got != orchd.AgentStateIdle {
		t.Fatalf("AgentStateFrom(idle) = %q, want %q", got, orchd.AgentStateIdle)
	}
}

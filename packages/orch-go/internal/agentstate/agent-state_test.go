package agentstate

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent-state.ts") {
		switch call.Fn {
		case "isTurnState":
			parity.Same(t, call, IsTurnState(orchd.AgentState(parity.Arg[string](t, call, 0))))
		case "isRunEndState":
			parity.Same(t, call, IsRunEndState(orchd.AgentState(parity.Arg[string](t, call, 0))))
		case "isAgentState":
			parity.Same(t, call, IsAgentState(orchd.AgentState(parity.Arg[string](t, call, 0))))
		case "agentStateFrom":
			parity.Same(t, call, ParseAgentState(parity.Arg[string](t, call, 0)))
		case "displayStatusState":
			parity.Same(t, call, DisplayStatusState(parity.Arg[orchd.StatusRow](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

func TestAgentStateFromUsesGeneratedEnum(t *testing.T) {
	if got := ParseAgentState("idle"); got != orchd.AgentStateIdle {
		t.Fatalf("AgentStateFrom(idle) = %q, want %q", got, orchd.AgentStateIdle)
	}
}

func TestDisplayStatusState(t *testing.T) {
	var rows []orchd.StatusRow
	if err := json.Unmarshal([]byte(`[
		{"key":"a","alive":true,"exited":false,"state":"working"},
		{"key":"b","alive":false,"exited":false,"state":"working"},
		{"key":"c","alive":true,"exited":true,"state":"working"}
	]`), &rows); err != nil {
		t.Fatal(err)
	}
	if DisplayStatusState(rows[0]) != "working" || DisplayStatusState(rows[1]) != "exited" || DisplayStatusState(rows[2]) != "exited" {
		t.Fatal("DisplayStatusState")
	}
}

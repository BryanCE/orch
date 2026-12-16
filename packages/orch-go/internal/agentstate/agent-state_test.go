package agentstate_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent-state.ts") {
		switch call.Fn {
		case "isTurnState":
			parity.Same(t, call, agentstate.IsTurnState(orchd.AgentState(parity.Arg[string](t, call, 0))))
		case "isRunEndState":
			parity.Same(t, call, agentstate.IsRunEndState(orchd.AgentState(parity.Arg[string](t, call, 0))))
		case "isAgentState":
			parity.Same(t, call, orchd.AgentState(parity.Arg[string](t, call, 0)).Valid())
		case "agentStateFrom":
			parity.Same(t, call, agentstate.ParseAgentState(parity.Arg[string](t, call, 0)))
		case "displayStatusState":
			parity.Same(t, call, agentstate.DisplayStatusState(parity.Arg[orchd.StatusRow](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

func TestAgentStateFromUsesGeneratedEnum(t *testing.T) {
	if got := agentstate.ParseAgentState("idle"); got != orchd.AgentStateIdle {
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
	if agentstate.DisplayStatusState(rows[0]) != "working" || agentstate.DisplayStatusState(rows[1]) != "exited" || agentstate.DisplayStatusState(rows[2]) != "exited" {
		t.Fatal("DisplayStatusState")
	}
}

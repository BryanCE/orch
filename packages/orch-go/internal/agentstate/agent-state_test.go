package agentstate_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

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

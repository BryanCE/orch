package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAgentIDParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/shared/agent-id.ts") {
		if testCall.Fn != "isAgentId" {
			t.Fatalf("unknown function %q", testCall.Fn)
		}
		value := parity.Arg[any](t, testCall, 0)
		parity.Same(t, testCall, IsAgentId(value))
	}
}

func TestAgentIdFromRow(t *testing.T) {
	if value, err := AgentIdFromRow("id"); err != nil || value != "id" {
		t.Fatalf("AgentIdFromRow = %q, %v", value, err)
	}
	if _, err := AgentIdFromRow(" id"); err == nil {
		t.Fatal("AgentIdFromRow accepted a value with surrounding whitespace")
	}
}

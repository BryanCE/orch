package shared_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

func TestAgentIdFromRow(t *testing.T) {
	if value, err := shared.AgentIdFromRow("id"); err != nil || value != "id" {
		t.Fatalf("AgentIdFromRow = %q, %v", value, err)
	}
	if _, err := shared.AgentIdFromRow(" id"); err == nil {
		t.Fatal("AgentIdFromRow accepted a value with surrounding whitespace")
	}
}

package agent_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type agentReadLoggerFake struct {
	types.Logger
	forAgent string
}

func (fake *agentReadLoggerFake) ForAgent(agentID types.AgentId) types.Logger {
	fake.forAgent = string(agentID)
	return fake
}

func TestAgentLogger(t *testing.T) {
	logger := &agentReadLoggerFake{}
	if got := shared.AgentLogger(logger, "bad id"); got != logger {
		t.Fatal("logger for a non-agent key was changed")
	}
	if logger.forAgent != "" {
		t.Fatalf("ForAgent called for malformed key %q", logger.forAgent)
	}
	if got := shared.AgentLogger(logger, "0123456789"); got != logger {
		t.Fatal("ForAgent result was not returned")
	}
	if logger.forAgent != "0123456789" {
		t.Fatalf("ForAgent key = %q", logger.forAgent)
	}
}

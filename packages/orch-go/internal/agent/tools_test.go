package agent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type agentToolsHarnessFake struct {
	types.HarnessApi
	tools map[string]types.HarnessTool
}

func (fake *agentToolsHarnessFake) RegisterTool(tool types.HarnessTool) {
	fake.tools[tool.Name()] = tool
}

type agentToolsPresenceFake struct {
	questionID string
}

func (fake *agentToolsPresenceFake) OwnPresenceKey(context.Context, types.HarnessContext) (string, error) {
	return "agent-key", nil
}

func (fake *agentToolsPresenceFake) WaitAnswer(_ context.Context, questionID string) (string, string, error) {
	fake.questionID = questionID
	return "delivery", "answer text", nil
}

type agentToolsDaemonFake struct {
	types.DaemonLink
	notice types.AgentNotice
}

func (fake *agentToolsDaemonFake) PostQuestion(_ context.Context, notice types.AgentNotice) error {
	fake.notice = notice
	return nil
}

func TestRegisterAgentTools(t *testing.T) {
	harness := &agentToolsHarnessFake{tools: make(map[string]types.HarnessTool)}
	presence := &agentToolsPresenceFake{}
	daemon := &agentToolsDaemonFake{}
	err := RegisterAgentTools(harness, presence, types.AgentToolsOptions{
		Daemon: daemon,
		Notify: func(types.BridgeNotification) {},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tool, ok := harness.tools["orch_ask"]
	if !ok {
		t.Fatalf("orch_ask was not registered; tools: %v", toolNames(harness.tools))
	}
	result := tool.Execute("call-id", json.RawMessage(`{"question":"Should I continue?"}`), nil, nil, nil)
	var got types.BridgeToolResult
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("tool result is invalid: %s: %v", result, err)
	}
	if len(got.Content) != 1 || got.Content[0].Text != "answer text" {
		t.Fatalf("tool result = %#v", got)
	}
	if daemon.notice.AgentId != "agent-key" || daemon.notice.Question != "Should I continue?" || daemon.notice.QuestionId != presence.questionID {
		t.Fatalf("posted question %#v; waiter question ID %q", daemon.notice, presence.questionID)
	}
}

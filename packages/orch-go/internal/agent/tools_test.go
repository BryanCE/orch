package agent_test

import (
	"context"
	"encoding/json"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type agentToolsHarnessFake struct {
	types.HarnessApi
	tools    map[string]types.HarnessTool
	handlers map[string]types.HarnessEventHandler
}

func (fake *agentToolsHarnessFake) On(event string, handler types.HarnessEventHandler) {
	fake.handlers[event] = handler
}

func (fake *agentToolsHarnessFake) RegisterTool(tool types.HarnessTool) {
	fake.tools[tool.Name()] = tool
}

func (fake *agentToolsHarnessFake) RegisterCommand(string, types.HarnessCommandOptions) {}

// agentToolsDaemonFake answers the daemon calls presence and orch_ask make. A question it is posted is
// answered by the presence the test gives it, as orchd would answer it with a delivery.
type agentToolsDaemonFake struct {
	types.DaemonLink
	notice   types.AgentNotice
	presence *agent.AgentPresence
}

func (fake *agentToolsDaemonFake) Identify(context.Context, string, orchd.Optional[string]) (orchd.Optional[string], error) {
	return orchd.Some("agent-key"), nil
}

func (fake *agentToolsDaemonFake) Attach(context.Context, string, func(types.BridgeDelivery), func()) {
}

func (fake *agentToolsDaemonFake) Ask(context.Context, types.RpcMethod, json.RawMessage) (json.RawMessage, error) {
	return nil, nil
}

func (fake *agentToolsDaemonFake) ReportStatus(context.Context, string, types.StatusPatch) (bool, error) {
	return true, nil
}

func (fake *agentToolsDaemonFake) PostQuestion(_ context.Context, notice types.AgentNotice) error {
	fake.notice = notice
	go func() {
		for !fake.presence.SettleAnswer(types.DeliveryId("delivery"), types.QuestionId(notice.QuestionId), "answer text") {
			runtime.Gosched()
		}
	}()
	return nil
}

func newAgentToolsHarness() *agentToolsHarnessFake {
	return &agentToolsHarnessFake{tools: map[string]types.HarnessTool{}, handlers: map[string]types.HarnessEventHandler{}}
}

func TestRegisterAgentToolsOrchAsk(t *testing.T) {
	harness := newAgentToolsHarness()
	daemon := &agentToolsDaemonFake{}
	identity := types.HarnessIdentity{AgentID: "agent"}
	presence := agent.CreateAgentPresence(context.Background(), agent.NewPresenceOptions(identity, daemon, logtest.Discard{}))
	daemon.presence = presence
	var notified []orchd.NotifyRequest
	if err := agent.RegisterAgentTools(harness, presence, types.AgentToolsOptions{
		Daemon:   daemon,
		Getenv:   func(string) string { return "" },
		Identity: identity,
		Notify:   func(notification orchd.NotifyRequest) { notified = append(notified, notification) },
	}, nil); err != nil {
		t.Fatal(err)
	}
	tool, ok := harness.tools["orch_ask"]
	if !ok {
		t.Fatalf("orch_ask was not registered; tools: %v", agent.ToolNames(harness.tools))
	}
	result := tool.Execute(context.Background(), "call-id", json.RawMessage(`{"question":"Should I continue?"}`), nil, nil, nil)
	var got types.BridgeToolResult
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("tool result is invalid: %s: %v", result, err)
	}
	if len(got.Content) != 1 || got.Content[0].Text != "answer text" {
		t.Fatalf("tool result = %#v", got)
	}
	if len(notified) != 1 {
		t.Fatalf("notifications for one question = %d, want one asking notification", len(notified))
	}
	if daemon.notice.AgentId != "agent-key" || daemon.notice.Question != "Should I continue?" {
		t.Fatalf("posted question %#v", daemon.notice)
	}
	if presence.State.Asking != nil {
		t.Fatalf("asking state was not cleared: %#v", presence.State.Asking)
	}
	if presence.State.State != orchd.AgentStateIdle {
		t.Fatalf("state after the answer = %q, want the state before the question", presence.State.State)
	}
}

func TestToolExecutionStartRecordsWrites(t *testing.T) {
	harness := newAgentToolsHarness()
	identity := types.HarnessIdentity{AgentID: "agent"}
	presence := agent.CreateAgentPresence(context.Background(), agent.NewPresenceOptions(identity, &agentToolsDaemonFake{}, logtest.Discard{}))
	if err := agent.RegisterAgentTools(harness, presence, types.AgentToolsOptions{Daemon: &agentToolsDaemonFake{}, Getenv: func(string) string { return "" }, Identity: identity}, nil); err != nil {
		t.Fatal(err)
	}
	handler, ok := harness.handlers["tool_execution_start"]
	if !ok {
		t.Fatal("tool_execution_start was not registered")
	}
	handler(context.Background(), json.RawMessage(`{"toolName":"edit","args":{"path":"a.go"}}`), nil)
	handler(context.Background(), json.RawMessage(`{"toolName":"read","args":{"file_path":"b.go"}}`), nil)
	if len(presence.State.FilesTouched) != 1 || presence.State.FilesTouched[0] != "a.go" {
		t.Fatalf("files touched = %v, want only the written file", presence.State.FilesTouched)
	}
	if !presence.State.LastTool.Set || presence.State.LastTool.Value != "read" {
		t.Fatalf("last tool = %v, want read", presence.State.LastTool)
	}
	if !presence.State.CurrentFile.Set || presence.State.CurrentFile.Value != "b.go" {
		t.Fatalf("current file = %v, want b.go", presence.State.CurrentFile)
	}
}

func TestHarnessBridgeOwnKeyIsNilUntilIdentified(t *testing.T) {
	presence := agent.CreateAgentPresence(context.Background(), agent.NewPresenceOptions(types.HarnessIdentity{}, nil, logtest.Discard{}))
	bridge := agent.NewHarnessBridge(presence, true)
	if bridge.OwnKey() != nil || !bridge.Worker() {
		t.Fatal("a bridge with no key reported one")
	}
	presence.State.Key = "agent-1"
	if key := bridge.OwnKey(); key == nil || *key != "agent-1" {
		t.Fatalf("key = %v", key)
	}
}

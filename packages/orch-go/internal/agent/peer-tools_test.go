package agent_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type peerToolHarnessFake struct {
	types.HarnessApi
	tools    map[string]types.HarnessTool
	commands map[string]types.HarnessCommandOptions
}

func (fake *peerToolHarnessFake) RegisterTool(tool types.HarnessTool) {
	fake.tools[tool.Name()] = tool
}
func (fake *peerToolHarnessFake) RegisterCommand(name string, options types.HarnessCommandOptions) {
	fake.commands[name] = options
}

type peerToolsPresenceFake struct{}

func (peerToolsPresenceFake) OwnPresenceKey(context.Context, types.HarnessContext) (string, error) {
	return "self", nil
}

type peerToolsContextFake struct{ types.HarnessContext }

func (peerToolsContextFake) Notify(string, types.HarnessNoticeLevel) {}

type peerToolsDaemonFake struct {
	types.DaemonLink
	view json.RawMessage
}

func (fake peerToolsDaemonFake) Ask(_ context.Context, method types.RpcMethod, _ json.RawMessage) (json.RawMessage, error) {
	if method == types.RpcMethod("peer-view") {
		return fake.view, nil
	}
	return json.RawMessage(`{}`), nil
}

func TestRegisterPeerTools(t *testing.T) {
	view, err := json.Marshal(orchd.PeerView{Peers: []orchd.PeerViewPeer{}, Spaces: map[string]orchd.Optional[string]{}, Drive: map[string]orchd.DriveState{}, Visible: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := peerToolsContextFake{}
	for _, test := range []struct {
		name       string
		credential string
		wantTools  []string
	}{
		{name: "orchestrator", wantTools: []string{"orch_agents", "orch_read"}},
		{name: "worker", credential: "abcdefghij", wantTools: []string{"orch_agents", "orch_read", "orch_send"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(orchd.LaunchEnv, test.credential)
			harness := &peerToolHarnessFake{tools: map[string]types.HarnessTool{}, commands: map[string]types.HarnessCommandOptions{}}
			if err := agent.RegisterPeerTools(harness, peerToolsPresenceFake{}, peerToolsDaemonFake{view: view}, func(string) string { return "" }); err != nil {
				t.Fatal(err)
			}
			if len(harness.commands) != 2 {
				t.Fatalf("registered %d commands, want 2", len(harness.commands))
			}
			checkRegisteredPeerTools(t, harness, ctx, test.wantTools)
			args := ""
			if err := harness.commands["tell"].Handler(context.Background(), &args, ctx); err != nil {
				t.Fatalf("tell handler: %v", err)
			}
			if err := harness.commands["peers"].Handler(context.Background(), nil, ctx); err != nil {
				t.Fatalf("peers handler: %v", err)
			}
		})
	}
}

// checkRegisteredPeerTools checks the registered tool set and runs each one once.
func checkRegisteredPeerTools(t *testing.T, harness *peerToolHarnessFake, ctx peerToolsContextFake, wantTools []string) {
	t.Helper()
	if len(harness.tools) != len(wantTools) {
		t.Fatalf("registered tools %v, want %v", agent.ToolNames(harness.tools), wantTools)
	}
	for _, name := range wantTools {
		tool, ok := harness.tools[name]
		if !ok {
			t.Fatalf("tool %q was not registered", name)
		}
		params := json.RawMessage(`{}`)
		if name != "orch_agents" {
			params = json.RawMessage(`{"target":"missing","text":"hello"}`)
		}
		result := tool.Execute(context.Background(), "test", params, nil, nil, ctx)
		var got types.BridgeToolResult
		if err := json.Unmarshal(result, &got); err != nil {
			t.Fatalf("%s handler returned invalid result: %s: %v", name, result, err)
		}
		if len(got.Content) != 1 || got.Content[0].Type != "text" {
			t.Fatalf("%s result = %#v", name, got)
		}
	}
}

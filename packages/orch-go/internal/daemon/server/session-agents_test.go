package server_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// parityAdapter is the real adapter the parity script names by id, with its acp role or its server role
// dropped when the script asks.
func parityAdapter(t *testing.T, id string, noAcp, noServer bool) types.AgentAdapter {
	t.Helper()
	var adapter types.AgentAdapter
	switch id {
	case "codex":
		adapter = adapters.CodexAdapterValue()
	case "opencode":
		adapter = adapters.OpencodeAdapterValue()
	default:
		t.Fatalf("no Go adapter for parity id %q", id)
	}
	if noAcp {
		adapter.Acp = nil
	}
	if noServer {
		adapter.Server = nil
	}
	return adapter
}

// withRecordedPassword is env with the server password the TypeScript run recorded. The opencode adapter
// mints a random password once per process, so two processes never agree on its value; the test checks
// that Go holds one and compares everything else.
func withRecordedPassword(t *testing.T, call parity.Call, env any) any {
	t.Helper()
	const key = "OPENCODE_PASSWORD"
	encoded, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("%s: marshal the Go result: %v", call.Fn, err)
	}
	var got, want map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil || got == nil {
		return env
	}
	if err := json.Unmarshal(call.Result, &want); err != nil {
		return env
	}
	password, held := textAt(got, key)
	recorded, recordedHeld := textAt(want, key)
	if !held || !recordedHeld {
		return env
	}
	if password == "" {
		t.Errorf("%s: the Go %s is empty", call.Fn, key)
		return env
	}
	got[key] = recorded
	return got
}

func TestSessionAgentsParity(t *testing.T) {
	var sessions server.HeldSessions
	for _, call := range parity.LiveCalls(t, "scripts/parity/daemon/server/session-agents.ts") {
		switch call.Fn {
		case "sessionDriver":
			adapter := parityAdapter(t, parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 2), parity.Arg[bool](t, call, 3))
			parity.Same(t, call, server.SessionDriver(adapter, parity.Arg[types.FormId](t, call, 1)) != nil)
		case "requireSessionDriver":
			adapter := parityAdapter(t, parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 2), parity.Arg[bool](t, call, 3))
			_, err := server.RequireSessionDriver(adapter, parity.Arg[types.FormId](t, call, 1))
			parity.SameResult(t, call, true, err)
		case "terminalAttach":
			adapter := parityAdapter(t, parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 1), parity.Arg[bool](t, call, 2))
			parity.Same(t, call, server.TerminalAttach(adapter) != nil)
		case "terminalClientEnv":
			adapter := parityAdapter(t, parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 2), parity.Arg[bool](t, call, 3))
			parity.Same(t, call, withRecordedPassword(t, call, server.TerminalClientEnv(adapter, parity.Arg[*types.FormId](t, call, 1))))
		case "sharesProcess":
			parity.Same(t, call, sessions.SharesProcess(parity.Arg[string](t, call, 0)))
		case "holdsSession":
			parity.Same(t, call, sessions.holds(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

// TestSessionAgentsRegistry runs the held-session registry with entries the test made, so no process starts.
func TestSessionAgentsRegistry(t *testing.T) {
	var sessions server.HeldSessions
	var mu sync.Mutex
	ended := map[string]int{}
	entries := map[string]*server.SessionEntry{}
	for _, key := range []string{"agent-a", "agent-b"} {
		entry := &server.SessionEntry{shared: key == "agent-a", end: func(context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			ended[key]++
			return nil
		}}
		entries[key] = entry
		sessions.set(key, entry)
	}
	if !sessions.holds("agent-a") || !sessions.SharesProcess("agent-a") {
		t.Fatal("agent-a is held and shares its process")
	}
	if !sessions.holds("agent-b") || sessions.SharesProcess("agent-b") {
		t.Fatal("agent-b is held and does not share its process")
	}
	if err := sessions.EndAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ended["agent-a"] != 1 || ended["agent-b"] != 1 {
		t.Fatalf("ends = %v, want each held session ended once", ended)
	}
	if err := sessions.End(context.Background(), "agent-missing"); err != nil {
		t.Fatalf("ending a key nothing holds = %v, want nil", err)
	}
}

// textAt is the text a decoded record holds at key, and false when it holds no text there.
func textAt(record map[string]any, key string) (string, bool) {
	switch held := record[key].(type) {
	case string:
		return held, true
	default:
		return "", false
	}
}

package notify

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func monitorString(value string) *string { return &value }

func mintedAgentID(t *testing.T) string {
	t.Helper()
	id, err := shared.MintAgentId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestInWatcherScope(t *testing.T) {
	agent := mintedAgentID(t)
	scope := types.ResolvedCallerScope{Mine: true, Address: monitorString("me")}
	callerSpace := monitorString("alpha")

	// Mail keyed by the session's own key is the one event of its own the session watches.
	if !InWatcherScope(map[string]any{"key": "me", "type": "message"}, scope, callerSpace) {
		t.Fatal("the session's own mail was not watched")
	}
	if InWatcherScope(map[string]any{"key": "me", "type": "transition"}, scope, callerSpace) {
		t.Fatal("the session's own transition was watched")
	}

	spawned := map[string]any{"key": agent, "type": "transition", "space": "alpha", "spawnedBy": "me"}
	if !InWatcherScope(spawned, scope, callerSpace) {
		t.Fatal("an agent the caller spawned was not watched")
	}
	held := map[string]any{"key": agent, "type": "transition", "space": "alpha", "spawnedBy": "me", "holder": "someone-else"}
	if InWatcherScope(held, scope, callerSpace) {
		t.Fatal("an agent another orch holds was watched as mine")
	}
	elsewhere := map[string]any{"key": agent, "type": "transition", "space": "beta", "spawnedBy": "me"}
	if InWatcherScope(elsewhere, scope, callerSpace) {
		t.Fatal("an agent in another space was watched")
	}
	if InWatcherScope(map[string]any{"key": "not-an-agent-id", "type": "transition", "space": "alpha"}, scope, callerSpace) {
		t.Fatal("a key that is no agent id was watched")
	}
	wide := types.ResolvedCallerScope{Mine: false, Address: monitorString("me")}
	if !InWatcherScope(map[string]any{"key": agent, "type": "transition", "space": "alpha"}, wide, callerSpace) {
		t.Fatal("a space-wide watcher missed an agent in its space")
	}
}

func TestOnMonitor(t *testing.T) {
	on := OnMonitor([]orchd.AgentState{"done", "waiting", "asking"})
	cases := []struct {
		name  string
		event map[string]any
		want  bool
	}{
		{"mail", map[string]any{"type": "message"}, true},
		{"a state on the list", map[string]any{"type": "transition", "oldState": "working", "newState": "done"}, true},
		{"a state off the list", map[string]any{"type": "transition", "oldState": "working", "newState": "idle"}, false},
		{"the end of a lock wait", map[string]any{"type": "transition", "oldState": "waiting", "newState": "working"}, true},
		{"a question", map[string]any{"type": "asking", "oldState": "working", "newState": "asking"}, true},
		{"a close", map[string]any{"type": "closed", "oldState": "done", "newState": "closed"}, false},
	}
	for _, c := range cases {
		if got := on(c.event); got != c.want {
			t.Errorf("%s: on = %v, want %v", c.name, got, c.want)
		}
	}
	off := OnMonitor([]orchd.AgentState{"done"})
	if off(map[string]any{"type": "transition", "oldState": "waiting", "newState": "working"}) {
		t.Error("a lock wait ended without waiting on the list")
	}
}

func TestRenderEventLineMail(t *testing.T) {
	mail := map[string]any{"id": "abc-123-def", "from": "bob", "text": "hello \n  world"}
	got := RenderEventLine(map[string]any{"type": "message", "key": "k", "mail": mail}, nil, 80)
	if got != "MESSAGE abc from bob: hello world" {
		t.Fatalf("mail line = %q", got)
	}
	anonymous := map[string]any{"id": "abc-123", "from": nil, "text": "hi"}
	got = RenderEventLine(map[string]any{"type": "message", "key": "k", "mail": anonymous}, monitorString("coord"), 80)
	if got != "MESSAGE abc: hi" {
		t.Fatalf("mail line with no sender = %q", got)
	}
}

func TestRenderEventLineStateChange(t *testing.T) {
	coordinate := monitorString("tab-1")
	event := map[string]any{"type": "transition", "key": "k", "oldState": "working", "newState": "done", "lastText": "all done"}
	titled := map[string]any{"type": "transition", "key": "k", "oldState": "working", "newState": "done", "lastText": "all done", "space": "tab-1"}
	want := NotificationText(titled, true, 80)["title"] + "  working" + util.ARROW + "done"
	if got := RenderEventLine(event, coordinate, 80); got != want {
		t.Fatalf("transition line = %q, want %q", got, want)
	}

	asking := map[string]any{"type": "asking", "key": "k", "oldState": "working", "newState": "asking", "askCount": float64(2), "gaveUp": true}
	titledAsking := map[string]any{"type": "asking", "key": "k", "oldState": "working", "newState": "asking", "askCount": float64(2), "gaveUp": true, "space": ""}
	want = NotificationText(titledAsking, true, 80)["title"] + "  working" + util.ARROW + "asking (asked 2x; gave up)"
	if got := RenderEventLine(asking, nil, 80); got != want {
		t.Fatalf("asking line = %q, want %q", got, want)
	}

	harness := map[string]any{"type": "harness", "key": "k", "newState": "harness", "event": "tool", "summary": "ran"}
	titledHarness := map[string]any{"type": "harness", "key": "k", "newState": "harness", "event": "tool", "summary": "ran", "space": "tab-1"}
	if got, want := RenderEventLine(harness, coordinate, 80), NotificationText(titledHarness, true, 80)["title"]; got != want {
		t.Fatalf("harness line = %q, want %q", got, want)
	}
}

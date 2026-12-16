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
	scope := types.ResolvedCallerScope{Mine: true, Address: orchd.Some("me")}
	callerSpace := orchd.Some("alpha")

	// Mail keyed by the session's own key is the one event of its own the session watches.
	if !InWatcherScope(View{Key: "me", Type: "message"}, scope, callerSpace) {
		t.Fatal("the session's own mail was not watched")
	}
	if InWatcherScope(View{Key: "me", Type: "transition"}, scope, callerSpace) {
		t.Fatal("the session's own transition was watched")
	}

	spawned := View{Key: agent, Type: "transition", Space: orchd.Some("alpha"), SpawnedBy: "me"}
	if !InWatcherScope(spawned, scope, callerSpace) {
		t.Fatal("an agent the caller spawned was not watched")
	}
	held := spawned
	held.Holder = "someone-else"
	if InWatcherScope(held, scope, callerSpace) {
		t.Fatal("an agent another orch holds was watched as mine")
	}
	elsewhere := spawned
	elsewhere.Space = orchd.Some("beta")
	if InWatcherScope(elsewhere, scope, callerSpace) {
		t.Fatal("an agent in another space was watched")
	}
	if InWatcherScope(View{Key: "not-an-agent-id", Type: "transition", Space: orchd.Some("alpha")}, scope, callerSpace) {
		t.Fatal("a key that is no agent id was watched")
	}
	wide := types.ResolvedCallerScope{Mine: false, Address: orchd.Some("me")}
	if !InWatcherScope(View{Key: agent, Type: "transition", Space: orchd.Some("alpha")}, wide, callerSpace) {
		t.Fatal("a space-wide watcher missed an agent in its space")
	}
}

func transition(oldState, newState string) View {
	return View{Type: "transition", OldState: orchd.Some(oldState), NewState: newState}
}

func TestOnMonitor(t *testing.T) {
	on := OnMonitor([]orchd.AgentState{"done", "waiting", "asking"})
	cases := []struct {
		name  string
		event View
		want  bool
	}{
		{"mail", View{Type: "message"}, true},
		{"a state on the list", transition("working", "done"), true},
		{"a state off the list", transition("working", "idle"), false},
		{"the end of a lock wait", transition("waiting", "working"), true},
		{"a question", View{Type: "asking", OldState: orchd.Some("working"), NewState: "asking"}, true},
		{"a close", View{Type: "closed", OldState: orchd.Some("done"), NewState: "closed"}, false},
	}
	for _, c := range cases {
		if got := on(c.event); got != c.want {
			t.Errorf("%s: on = %v, want %v", c.name, got, c.want)
		}
	}
	off := OnMonitor([]orchd.AgentState{"done"})
	if off(transition("waiting", "working")) {
		t.Error("a lock wait ended without waiting on the list")
	}
}

func TestRenderEventLineMail(t *testing.T) {
	mail := &orchd.NotifyMail{Id: "abc-123-def", From: monitorString("bob"), Text: "hello \n  world"}
	got := RenderEventLine(View{Type: "message", Key: "k", Mail: mail}, "", 80)
	if got != "MESSAGE abc from bob: hello world" {
		t.Fatalf("mail line = %q", got)
	}
	anonymous := &orchd.NotifyMail{Id: "abc-123", Text: "hi"}
	got = RenderEventLine(View{Type: "message", Key: "k", Mail: anonymous}, "coord", 80)
	if got != "MESSAGE abc: hi" {
		t.Fatalf("mail line with no sender = %q", got)
	}
}

func TestRenderEventLineStateChange(t *testing.T) {
	coordinate := "tab-1"
	event := View{Type: "transition", Key: "k", OldState: orchd.Some("working"), NewState: "done", LastText: orchd.Some("all done")}
	titled := event
	titled.Space = orchd.Some(coordinate)
	want := NotificationText(titled, true, 80).Title + "  working" + util.ARROW + "done"
	if got := RenderEventLine(event, coordinate, 80); got != want {
		t.Fatalf("transition line = %q, want %q", got, want)
	}

	asking := View{Type: "asking", Key: "k", OldState: orchd.Some("working"), NewState: "asking", AskCount: 2, GaveUp: true}
	titledAsking := asking
	titledAsking.Space = orchd.Some("")
	want = NotificationText(titledAsking, true, 80).Title + "  working" + util.ARROW + "asking (asked 2x; gave up)"
	if got := RenderEventLine(asking, "", 80); got != want {
		t.Fatalf("asking line = %q, want %q", got, want)
	}

	harness := View{Type: "harness", Key: "k", NewState: "harness", Event: "tool", Summary: "ran"}
	titledHarness := harness
	titledHarness.Space = orchd.Some(coordinate)
	if got, want := RenderEventLine(harness, coordinate, 80), NotificationText(titledHarness, true, 80).Title; got != want {
		t.Fatalf("harness line = %q, want %q", got, want)
	}
}

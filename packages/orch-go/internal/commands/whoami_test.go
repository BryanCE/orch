package commands_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func testCaller() orchd.Caller {
	pid := int64(77)
	sessionID := "sid"
	return orchd.Caller{Pid: 5, Session: &orchd.CallerSession{HarnessId: "claude", Pid: orchd.Some(pid), SessionId: orchd.Some(sessionID)}}
}

func TestWhoamiTextWithoutRow(t *testing.T) {
	got := commands.WhoamiText(commands.CallerSelf{Kind: "session"}, testCaller())
	want := "You are a claude session. orch has no row for this caller.\n  sent process 5\n  sent harness marker claude, session id sid, session pid 77"
	if got != want {
		t.Fatalf("got %q", got)
	}
	bare := commands.WhoamiText(commands.CallerSelf{Kind: "operator"}, orchd.Caller{Pid: 9})
	if bare != "You are the human (operator). orch has no row for this caller.\n  sent process 9\n  sent no harness marker" {
		t.Fatalf("bare = %q", bare)
	}
}

func TestWhoamiTextWithRow(t *testing.T) {
	view := orchd.AgentView{Id: "a1", Name: "elk", HarnessId: "pi", RootAgentId: "a1", CreatedAt: 0}
	view.Environment.Cwd = "/work"
	process := orchd.StoredProcess{Pid: 12, Liveness: "alive"}
	stored := orchd.StoredIdentity{Process: &process}
	got := commands.WhoamiText(commands.CallerSelf{Kind: "agent", View: &view, Stored: &stored, Depth: 2}, testCaller())
	for _, want := range []string{
		"You are elk (a1), a spawned agent.",
		"  harness pi, label none, created 1970-01-01 00:00:00",
		"  role orch, space none, depth 2, spawned by nobody",
		"  held by nobody",
		"  cwd /work",
		"  model default, thinking default",
		"  stored process 12 on an unknown host, since 1970-01-01 00:00:00, alive",
		"  stored session token none, claimed never",
		"warning: the row's harness is pi, but this caller is claude",
		"warning: the stored process 12 is not this caller's process 5",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestWhoamiJSON(t *testing.T) {
	text, err := commands.WhoamiJSON(commands.CallerSelf{Kind: "operator"}, orchd.Caller{Pid: 9})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "{\n  \"caller\": {") || !strings.HasSuffix(text, "}\n") {
		t.Fatalf("text = %q", text)
	}
}

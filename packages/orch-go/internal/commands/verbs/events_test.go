package verbs

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func eventAt(key string, state orchd.AgentState, space ...string) (orchd.NotifyEvent, error) {
	body := orchd.NotifyEventTransition{Key: key, NewState: orchd.TransitionState(state), Type: orchd.Transition}
	if len(space) > 0 {
		body.Space = space[0]
	}
	return orchd.NewNotifyEventTransition(body)
}

func TestPassesStates(t *testing.T) {
	only := map[string]struct{}{"done": {}}
	hide := map[string]struct{}{"error": {}}
	blocked, err := eventAt("k", "blocked")
	if err != nil {
		t.Fatal(err)
	}
	done, err := eventAt("k", "done")
	if err != nil {
		t.Fatal(err)
	}
	failed, err := eventAt("k", "error")
	if err != nil {
		t.Fatal(err)
	}
	if !PassesStates(EventsOptions{})(blocked) {
		t.Fatal("no filters keeps every state")
	}
	if PassesStates(EventsOptions{Only: only})(blocked) || !PassesStates(EventsOptions{Only: only})(done) {
		t.Fatal("--only keeps its states")
	}
	if PassesStates(EventsOptions{Hide: hide})(failed) || !PassesStates(EventsOptions{Hide: hide})(done) {
		t.Fatal("--hide drops its states")
	}
}

func TestEventAcceptorTargets(t *testing.T) {
	me := "me"
	scope := policy.ResolvedCallerScope{Mine: false, Address: orchd.Some(me)}
	options := EventsOptions{Targets: []string{"w"}}
	items := map[string]struct{}{"w": {}}
	accepts := EventAcceptor(options, items, scope, orchd.Optional[string]{})
	watched, err := eventAt("w", "done")
	if err != nil {
		t.Fatal(err)
	}
	if !accepts(watched) {
		t.Fatal("a watched key passes when the scope is space-wide")
	}
	unwatched, err := eventAt("other", "done")
	if err != nil {
		t.Fatal(err)
	}
	if accepts(unwatched) {
		t.Fatal("an unwatched key is dropped")
	}
	own, err := eventAt("me", "done")
	if err != nil {
		t.Fatal(err)
	}
	if accepts(own) {
		t.Fatal("the caller's own key carries only message events")
	}
}

func TestEventsScopeNotice(t *testing.T) {
	terminal, pipe := orchd.Some(true), orchd.Some(false)
	mine := policy.ResolvedCallerScope{Mine: true}
	if got := eventsScopeNotice(EventsOptions{}, mine, terminal); got == nil || *got != "watching my agents from now on" {
		t.Fatalf("mine: %v", got)
	}
	if got := eventsScopeNotice(EventsOptions{}, policy.ResolvedCallerScope{}, terminal); got == nil || *got != "watching all agents from now on" {
		t.Fatalf("all: %v", got)
	}
	if eventsScopeNotice(EventsOptions{}, mine, pipe) != nil || eventsScopeNotice(EventsOptions{JSON: true}, mine, terminal) != nil {
		t.Fatal("a parser is told nothing")
	}
	seq := int64(3)
	if eventsScopeNotice(EventsOptions{SinceSeq: orchd.Some(seq)}, mine, terminal) != nil || eventsScopeNotice(EventsOptions{Targets: []string{"a"}}, mine, terminal) != nil {
		t.Fatal("a replay or a narrowed stream is told nothing")
	}
}

type fakeTransport struct{}

func (fakeTransport) Done() <-chan struct{} { return nil }
func (fakeTransport) Close()                {}

func TestStartEventsLiveStream(t *testing.T) {
	var notices []string
	started := false
	terminal := false
	ports := eventsLiveStreamPorts{
		WriteNotice:    func(line string) { notices = append(notices, line) },
		StartTransport: func() EventsTransport { started = true; return fakeTransport{} },
		ToTerminal:     orchd.Some(terminal),
	}
	StartEventsLiveStream(EventsOptions{}, policy.ResolvedCallerScope{Mine: true}, ports)
	if !started || len(notices) != 1 || !strings.HasPrefix(notices[0], "orch events: you own no agents yet") {
		t.Fatalf("started %v notices %q", started, notices)
	}
	notices = nil
	ports.OwnedAgents = func() int { return 2 }
	StartEventsLiveStream(EventsOptions{}, policy.ResolvedCallerScope{Mine: true}, ports)
	if len(notices) != 0 {
		t.Fatalf("an owner is told nothing: %q", notices)
	}
}

func TestReadSinceSeq(t *testing.T) {
	invocation := cli.Invocation{}
	if got, err := readSinceSeq(invocation, orchd.Optional[string]{}); got.Set || err != nil {
		t.Fatalf("absent: %v %v", got, err)
	}
	if got, err := readSinceSeq(invocation, orchd.Some("7")); err != nil || got != orchd.Some(int64(7)) {
		t.Fatalf("seven: %v %v", got, err)
	}
	if _, err := readSinceSeq(invocation, orchd.Some("1.5")); err == nil || !strings.Contains(err.Error(), `--since-seq needs an integer, got "1.5"`) {
		t.Fatalf("bad: %v", err)
	}
}

func TestNamedTarget(t *testing.T) {
	invocation := cli.Invocation{}
	if got, err := namedTarget(invocation, "  w  "); err != nil || got != "w" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := namedTarget(invocation, "   "); err == nil {
		t.Fatal("a blank target is refused")
	}
}

func TestRenderEventJSON(t *testing.T) {
	event, err := eventAt("k", "done", "main")
	if err != nil {
		t.Fatal(err)
	}
	got := RenderEvent(event, true, 4, 400)
	if !strings.HasSuffix(got, `,"space":"main","streamSeq":4}`) || strings.Count(got, `"space"`) != 1 {
		t.Fatalf("with space: %s", got)
	}
	got = RenderEvent(event, true, 4, 400, "")
	if strings.Contains(got, `"space"`) || !strings.HasSuffix(got, `,"streamSeq":4}`) {
		t.Fatalf("without space: %s", got)
	}
}

func TestOwnedAgentCount(t *testing.T) {
	if ownedAgentCount(policy.ResolvedCallerScope{Mine: false}, nil) != 0 {
		t.Fatal("not mine owns nothing")
	}
	me := "me"
	if ownedAgentCount(policy.ResolvedCallerScope{Mine: true, Address: orchd.Some(me)}, nil) != 0 {
		t.Fatal("an empty fleet owns nothing")
	}
}

func TestEmptyScopeNotice(t *testing.T) {
	if got := emptyScopeNotice(orchd.StreamVerbMonitor); !strings.HasPrefix(got, "orch monitor: you own no agents yet") || !strings.HasSuffix(got, "now.\n") {
		t.Fatalf("got %q", got)
	}
}

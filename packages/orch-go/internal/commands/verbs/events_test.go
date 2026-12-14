package verbs

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func eventAt(key string, state orchd.AgentState, space ...*string) orchd.NotifyEvent {
	body := orchd.NotifyEventTransition{Key: key, NewState: orchd.TransitionState(state), Type: orchd.Transition}
	if len(space) > 0 {
		body.Space = space[0]
	}
	var event orchd.NotifyEvent
	if err := event.FromNotifyEvent0(body); err != nil {
		panic(err)
	}
	return event
}

func TestPassesStates(t *testing.T) {
	only := map[string]struct{}{"done": {}}
	hide := map[string]struct{}{"error": {}}
	if !PassesStates(EventsOptions{})(eventAt("k", "blocked")) {
		t.Fatal("no filters keeps every state")
	}
	if PassesStates(EventsOptions{Only: only})(eventAt("k", "blocked")) || !PassesStates(EventsOptions{Only: only})(eventAt("k", "done")) {
		t.Fatal("--only keeps its states")
	}
	if PassesStates(EventsOptions{Hide: hide})(eventAt("k", "error")) || !PassesStates(EventsOptions{Hide: hide})(eventAt("k", "done")) {
		t.Fatal("--hide drops its states")
	}
}

func TestEventAcceptorTargets(t *testing.T) {
	me := "me"
	scope := policy.ResolvedCallerScope{Mine: false, Address: &me}
	options := EventsOptions{Targets: []string{"w"}}
	items := map[string]struct{}{"w": {}}
	accepts := EventAcceptor(options, items, scope, nil)
	if !accepts(eventAt("w", "done")) {
		t.Fatal("a watched key passes when the scope is space-wide")
	}
	if accepts(eventAt("other", "done")) {
		t.Fatal("an unwatched key is dropped")
	}
	own := eventAt("me", "done")
	if accepts(own) {
		t.Fatal("the caller's own key carries only message events")
	}
}

func TestEventsScopeNotice(t *testing.T) {
	terminal, pipe := true, false
	mine := policy.ResolvedCallerScope{Mine: true}
	if got := EventsScopeNotice(EventsOptions{}, mine, &terminal); got == nil || *got != "watching my agents from now on" {
		t.Fatalf("mine: %v", got)
	}
	if got := EventsScopeNotice(EventsOptions{}, policy.ResolvedCallerScope{}, &terminal); got == nil || *got != "watching all agents from now on" {
		t.Fatalf("all: %v", got)
	}
	if EventsScopeNotice(EventsOptions{}, mine, &pipe) != nil || EventsScopeNotice(EventsOptions{JSON: true}, mine, &terminal) != nil {
		t.Fatal("a parser is told nothing")
	}
	seq := int64(3)
	if EventsScopeNotice(EventsOptions{SinceSeq: &seq}, mine, &terminal) != nil || EventsScopeNotice(EventsOptions{Targets: []string{"a"}}, mine, &terminal) != nil {
		t.Fatal("a replay or a narrowed stream is told nothing")
	}
}

type fakeTransport struct{ started bool }

func (fakeTransport) Done() <-chan struct{} { return nil }
func (fakeTransport) Close()                {}

func TestStartEventsLiveStream(t *testing.T) {
	var notices []string
	started := false
	terminal := false
	ports := EventsLiveStreamPorts{
		WriteNotice:    func(line string) { notices = append(notices, line) },
		StartTransport: func() EventsTransport { started = true; return fakeTransport{} },
		ToTerminal:     &terminal,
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
	if got, err := readSinceSeq(invocation, nil); got != nil || err != nil {
		t.Fatalf("absent: %v %v", got, err)
	}
	seven := "7"
	if got, err := readSinceSeq(invocation, &seven); err != nil || got == nil || *got != 7 {
		t.Fatalf("seven: %v %v", got, err)
	}
	bad := "1.5"
	if _, err := readSinceSeq(invocation, &bad); err == nil || !strings.Contains(err.Error(), `--since-seq needs an integer, got "1.5"`) {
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
	space := "main"
	event := eventAt("k", "done", &space)
	got := RenderEvent(event, true, 4, 400)
	if !strings.HasSuffix(got, `,"space":"main","streamSeq":4}`) || strings.Count(got, `"space"`) != 1 {
		t.Fatalf("with space: %s", got)
	}
	got = RenderEvent(event, true, 4, 400, nil)
	if strings.Contains(got, `"space"`) || !strings.HasSuffix(got, `,"streamSeq":4}`) {
		t.Fatalf("without space: %s", got)
	}
}

func TestOwnedAgentCount(t *testing.T) {
	if ownedAgentCount(policy.ResolvedCallerScope{Mine: false}, nil) != 0 {
		t.Fatal("not mine owns nothing")
	}
	me := "me"
	if ownedAgentCount(policy.ResolvedCallerScope{Mine: true, Address: &me}, nil) != 0 {
		t.Fatal("an empty fleet owns nothing")
	}
}

func TestEmptyScopeNotice(t *testing.T) {
	if got := emptyScopeNotice(orchd.StreamVerbMonitor); !strings.HasPrefix(got, "orch monitor: you own no agents yet") || !strings.HasSuffix(got, "now.\n") {
		t.Fatalf("got %q", got)
	}
}

package acp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/acp"
	"sync"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// linkEvents is a SessionLinkEvents that records every call by name, in order.
type linkEvents struct {
	mu      sync.Mutex
	calls   []string
	texts   []string
	errs    []error
	entries []orchd.SessionViewEntry
	asked   chan types.SessionAsk
	changed chan struct{}
}

func newLinkEvents() *linkEvents {
	return &linkEvents{asked: make(chan types.SessionAsk, 4), changed: make(chan struct{}, 256)}
}

func (e *linkEvents) record(call string) {
	e.mu.Lock()
	e.calls = append(e.calls, call)
	e.mu.Unlock()
	select {
	case e.changed <- struct{}{}:
	default:
	}
}

func (e *linkEvents) OnTurnStarted(id types.DeliveryId) { e.record("turn-started " + string(id)) }
func (e *linkEvents) OnEntries(entries []orchd.SessionViewEntry) {
	e.mu.Lock()
	e.entries = append(e.entries, entries...)
	e.mu.Unlock()
	e.record(fmt.Sprintf("entries %d", len(entries)))
}
func (e *linkEvents) OnTurnEnded(outcome types.TurnOutcome, text string) {
	e.mu.Lock()
	e.texts = append(e.texts, text)
	e.mu.Unlock()
	e.record("turn-ended " + string(outcome.State))
}
func (e *linkEvents) OnAsk(ask types.SessionAsk) string {
	e.asked <- ask
	e.record("ask " + string(ask.ToolCallId))
	return "q-" + string(ask.ToolCallId)
}
func (e *linkEvents) OnAsksSettled()                     { e.record("asks-settled") }
func (e *linkEvents) OnAskDropped(id types.QuestionId)   { e.record("ask-dropped " + string(id)) }
func (e *linkEvents) OnApplied(id types.DeliveryId)      { e.record("applied " + string(id)) }
func (e *linkEvents) OnOutcome(orchd.ControlOutcomeBody) { e.record("outcome") }
func (e *linkEvents) OnError(err error) {
	e.mu.Lock()
	e.errs = append(e.errs, err)
	e.mu.Unlock()
	e.record("error " + err.Error())
}
func (e *linkEvents) OnLoad()                    { e.record("load") }
func (e *linkEvents) OnReset(id types.SessionId) { e.record("reset " + string(id)) }

// has reports whether the call was recorded.
func (e *linkEvents) has(call string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, seen := range e.calls {
		if seen == call {
			return true
		}
	}
	return false
}

// waitFor blocks until the call has been recorded.
func (e *linkEvents) waitFor(t *testing.T, call string) {
	t.Helper()
	deadline := time.After(testWait)
	for !e.has(call) {
		select {
		case <-e.changed:
		case <-deadline:
			e.mu.Lock()
			defer e.mu.Unlock()
			t.Fatalf("never saw %q; saw %v", call, e.calls)
		}
	}
}

// deliveryOf builds a bridge delivery carrying a message.
func deliveryOf(t *testing.T, id string, message map[string]any) orchd.BridgeDelivery {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{"id": id, "message": message})
	if err != nil {
		t.Fatalf("marshal delivery: %v", err)
	}
	var delivery orchd.BridgeDelivery
	if err := json.Unmarshal(encoded, &delivery); err != nil {
		t.Fatalf("unmarshal delivery %s: %v", encoded, err)
	}
	return delivery
}

func openTestLink(t *testing.T, config *agentConfig, events *linkEvents) (*fakeAgent, acp.AcpLink) {
	t.Helper()
	agent, streams := newFakeAgent(t, config.reply)
	link, err := acp.OpenAcpLink(t.Context(), streams, acp.AcpOpenNew{Cwd: "/work"}, testClientInfo(), events)
	if err != nil {
		t.Fatalf("OpenAcpLink: %v", err)
	}
	t.Cleanup(func() { _ = link.Session.Close(context.Background()) })
	return agent, link
}

func TestOpenAcpLinkReportsAnOpenFailure(t *testing.T) {
	config := newAgentConfig()
	config.protocol = 9
	_, streams := newFakeAgent(t, config.reply)
	if _, err := acp.OpenAcpLink(t.Context(), streams, acp.AcpOpenNew{Cwd: "/work"}, testClientInfo(), newLinkEvents()); err == nil {
		t.Fatal("OpenAcpLink opened a session on a mismatched protocol")
	}
}

func TestAcpLinkTakesModelOnlyWithAModelOption(t *testing.T) {
	_, link := openTestLink(t, newAgentConfig(), newLinkEvents())
	want := []types.BridgeAction{"dispatch", "message", "answer", "model"}
	if got := link.Link.Takes(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Takes = %v, want %v", got, want)
	}
	_, streams := newFakeAgent(t, func(a *fakeAgent, method string, params json.RawMessage) any {
		if method == "session/new" {
			return json.RawMessage(`{"sessionId":"s1"}`)
		}
		return newAgentConfig().reply(a, method, params)
	})
	bare, err := acp.OpenAcpLink(t.Context(), streams, acp.AcpOpenNew{Cwd: "/work"}, testClientInfo(), newLinkEvents())
	if err != nil {
		t.Fatalf("OpenAcpLink: %v", err)
	}
	t.Cleanup(func() { _ = bare.Session.Close(context.Background()) })
	want = []types.BridgeAction{"dispatch", "message", "answer"}
	if got := bare.Link.Takes(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Takes without a model option = %v, want %v", got, want)
	}
}

func TestAcpLinkRunsQueuedPromptsInOrder(t *testing.T) {
	config := newAgentConfig()
	var promptMu sync.Mutex
	var prompts []string
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		var request struct {
			Prompt []struct {
				Text string `json:"text"`
			} `json:"prompt"`
		}
		_ = json.Unmarshal(params, &request)
		promptMu.Lock()
		prompts = append(prompts, request.Prompt[0].Text)
		promptMu.Unlock()
		agent.update(chunkUpdate("s1", "re: "+request.Prompt[0].Text))
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	events := newLinkEvents()
	_, link := openTestLink(t, config, events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "dispatch", "text": "one"}))
	link.Link.Push(deliveryOf(t, "d2", map[string]any{"action": "message", "text": "two"}))
	events.waitFor(t, "turn-started d2")
	events.waitFor(t, "applied d2")
	deadline := time.After(testWait)
	for {
		events.mu.Lock()
		texts := append([]string(nil), events.texts...)
		events.mu.Unlock()
		if len(texts) == 2 {
			if texts[0] != "re: one" || texts[1] != "re: two" {
				t.Errorf("turn texts = %v, want the reply of each prompt", texts)
			}
			break
		}
		select {
		case <-events.changed:
		case <-deadline:
			t.Fatalf("turns never ended; texts %v", texts)
		}
	}
	promptMu.Lock()
	defer promptMu.Unlock()
	if fmt.Sprint(prompts) != "[one two]" {
		t.Errorf("prompts = %v, want [one two]", prompts)
	}
}

func TestAcpLinkReportsAFailedTurn(t *testing.T) {
	config := newAgentConfig()
	config.prompt = func(*fakeAgent, json.RawMessage) any { return rpcFailure("model overloaded") }
	events := newLinkEvents()
	_, link := openTestLink(t, config, events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "dispatch", "text": "go"}))
	events.waitFor(t, "turn-ended error")
	events.mu.Lock()
	defer events.mu.Unlock()
	if len(events.errs) == 0 {
		t.Fatal("the failure was not reported")
	}
}

func TestAcpLinkRoutesAnAnswerToItsAsk(t *testing.T) {
	results := make(chan json.RawMessage, 1)
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		results <- agent.askPermission(permissionRequest("s1"))
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	events := newLinkEvents()
	_, link := openTestLink(t, config, events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "dispatch", "text": "go"}))
	select {
	case ask := <-events.asked:
		if ask.ToolCallId != "call-1" {
			t.Errorf("ask = %+v, want call-1", ask)
		}
	case <-time.After(testWait):
		t.Fatal("no ask was reported")
	}
	link.Link.Push(deliveryOf(t, "d2", map[string]any{"action": "answer", "questionId": "q-nope", "optionId": "allow"}))
	events.waitFor(t, "error No selectable ACP ask for q-nope")
	link.Link.Push(deliveryOf(t, "d3", map[string]any{"action": "answer", "questionId": "q-call-1", "optionId": "allow"}))
	events.waitFor(t, "applied d3")
	events.waitFor(t, "asks-settled")
	outcome := outcomeOfResult(t, <-results)
	if outcome["outcome"] != "selected" || outcome["optionId"] != "allow" {
		t.Errorf("outcome = %v, want allow selected", outcome)
	}
}

func TestAcpLinkAbortDropsOpenAsks(t *testing.T) {
	results := make(chan json.RawMessage, 1)
	config := newAgentConfig()
	config.prompt = func(agent *fakeAgent, params json.RawMessage) any {
		results <- agent.askPermission(permissionRequest("s1"))
		return json.RawMessage(`{"stopReason":"cancelled"}`)
	}
	events := newLinkEvents()
	agent, link := openTestLink(t, config, events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "dispatch", "text": "go"}))
	<-events.asked
	abort := link.Link.Abort()
	if abort == nil {
		t.Fatal("the link cannot abort")
	}
	abort()
	events.waitFor(t, "ask-dropped q-call-1")
	agent.expect("session/cancel")
	if outcome := outcomeOfResult(t, <-results); outcome["outcome"] != "cancelled" {
		t.Errorf("outcome = %v, want cancelled", outcome)
	}
	events.waitFor(t, "turn-ended aborted")
}

func TestAcpLinkResetStartsANewConversation(t *testing.T) {
	events := newLinkEvents()
	_, link := openTestLink(t, newAgentConfig(), events)
	reset := link.Link.Reset()
	if reset == nil {
		t.Fatal("the link cannot reset")
	}
	if err := reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	events.waitFor(t, "reset s2")
	if link.Session.SessionID() != "s2" {
		t.Errorf("SessionID = %q, want s2", link.Session.SessionID())
	}
}

func TestAcpLinkResetRefusesWhileATurnRuns(t *testing.T) {
	release := make(chan struct{})
	config := newAgentConfig()
	config.prompt = func(*fakeAgent, json.RawMessage) any {
		<-release
		return json.RawMessage(`{"stopReason":"end_turn"}`)
	}
	events := newLinkEvents()
	agent, link := openTestLink(t, config, events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "dispatch", "text": "go"}))
	agent.expect("session/prompt")
	err := link.Link.Reset()()
	if err == nil || err.Error() != "a turn is running; abort it before starting a new conversation" {
		t.Errorf("reset error = %v", err)
	}
	close(release)
	events.waitFor(t, "turn-ended done")
}

func TestAcpLinkCloseEndsTheSessionAndRefusesDeliveries(t *testing.T) {
	events := newLinkEvents()
	_, link := openTestLink(t, newAgentConfig(), events)
	link.Link.Close()
	select {
	case <-link.Session.Ended():
	case <-time.After(testWait):
		t.Fatal("the session never ended")
	}
	delivery := deliveryOf(t, "d9", map[string]any{"action": "dispatch", "text": "late"})
	link.Link.Push(delivery)
	events.mu.Lock()
	defer events.mu.Unlock()
	if len(events.errs) != 1 {
		t.Fatalf("errors = %v, want the closed-link error once", events.errs)
	}
}

func TestAcpLinkReportsAnUnknownAction(t *testing.T) {
	events := newLinkEvents()
	_, link := openTestLink(t, newAgentConfig(), events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "teleport"}))
	events.waitFor(t, `error unknown bridge action "teleport"`)
}

func TestAcpLinkEmitsNothingForAnAbortDelivery(t *testing.T) {
	events := newLinkEvents()
	_, link := openTestLink(t, newAgentConfig(), events)
	link.Link.Push(deliveryOf(t, "d1", map[string]any{"action": "abort"}))
	events.mu.Lock()
	defer events.mu.Unlock()
	if len(events.calls) != 0 {
		t.Errorf("an abort delivery recorded %v", events.calls)
	}
}

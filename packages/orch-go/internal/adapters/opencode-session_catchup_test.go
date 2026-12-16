package adapters_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// routedOpencodeServer answers each call by a fragment of its path, so calls made at once get their own answer.
type routedOpencodeServer struct {
	fakeOpencodeSessionServer
	routes map[string]any
}

func (server *routedOpencodeServer) Call(_ context.Context, _, path string, _ adapters.XrequestBody) (json.RawMessage, error) {
	for fragment, response := range server.routes {
		if strings.Contains(path, fragment) {
			return json.Marshal(response)
		}
	}
	return nil, nil
}

// linkEventLog records what a session link reports, one line per report, in order.
type linkEventLog struct{ lines chan string }

func (log linkEventLog) OnTurnStarted(id types.DeliveryId) { log.lines <- "started " + string(id) }
func (log linkEventLog) OnEntries(entries []orchd.SessionViewEntry) {
	for _, entry := range entries {
		said := ""
		if entry.Text != "" {
			said = entry.Text
		}
		log.lines <- "entry " + string(entry.Role) + " " + said
	}
}
func (log linkEventLog) OnTurnEnded(outcome types.TurnOutcome, said string) {
	failure := ""
	if outcome.Error.Set {
		failure = outcome.Error.Value
	}
	log.lines <- "ended " + string(outcome.State) + " [" + failure + "] " + said
}
func (log linkEventLog) OnAsk(ask types.SessionAsk) string {
	log.lines <- "ask " + ask.Title
	return "question"
}
func (log linkEventLog) OnAsksSettled()                   { log.lines <- "settled" }
func (log linkEventLog) OnAskDropped(id types.QuestionId) { log.lines <- "dropped " + string(id) }
func (linkEventLog) OnApplied(types.DeliveryId)           {}
func (linkEventLog) OnOutcome(orchd.ControlOutcomeBody)   {}
func (log linkEventLog) OnError(err error)                { log.lines <- "error " + err.Error() }
func (linkEventLog) OnLoad()                              {}
func (linkEventLog) OnReset(types.SessionId)              {}
func (log linkEventLog) want(t *testing.T, lines ...string) {
	t.Helper()
	for _, want := range lines {
		select {
		case got := <-log.lines:
			if got != want {
				t.Fatalf("link reported %q, want %q", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("link never reported %q", want)
		}
	}
}

func driveRouted(t *testing.T, routes map[string]any) (*routedOpencodeServer, linkEventLog) {
	t.Helper()
	server := &routedOpencodeServer{routes: routes}
	log := linkEventLog{lines: make(chan string, 16)}
	held := adapters.XdriveSession(context.Background(), adapters.XlendServer(server), "session", "/work", adapters.XsessionLaunch{Env: map[string]string{}}, nil, log, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }})
	t.Cleanup(func() { _ = held.Close(context.Background()) })
	return server, log
}

func TestCatchUpEndsTheTurnThatWentIdleInTheGapWithItsLastAssistantText(t *testing.T) {
	// Newest first, as opencode lists them.
	messages := []any{
		map[string]any{"type": "idle", "outcome": "failed", "error": map[string]any{"message": "model refused"}},
		map[string]any{"type": "assistant", "content": []any{map[string]any{"type": "text", "text": "final"}, map[string]any{"type": "text", "text": "answer"}}},
		map[string]any{"type": "assistant", "content": []any{map[string]any{"type": "text", "text": "earlier"}}},
		map[string]any{"type": "user", "id": "inbox-1"},
	}
	server, log := driveRouted(t, map[string]any{
		"/message":    map[string]any{"data": messages},
		"/active":     map[string]any{"data": map[string]any{}},
		"/permission": map[string]any{"data": []any{}},
	})
	server.listener.Event(adapters.XserverEvent{Type: "session.execution.started", Data: json.RawMessage(`{"sessionID":"session"}`)})
	log.want(t, "started ")
	server.listener.Resync()
	log.want(t, "entry assistant final\nanswer", "ended error [model refused] final\nanswer")
}

func TestCatchUpStartsTheTurnOpencodeListsAsRunningAndSettlesAnAskClosedInTheGap(t *testing.T) {
	server, log := driveRouted(t, map[string]any{
		"/message":    map[string]any{"data": []any{}},
		"/active":     map[string]any{"data": []any{map[string]any{"id": "other"}, map[string]any{"id": "session"}}},
		"/permission": map[string]any{"data": []any{map[string]any{"id": "still-open", "action": "bash", "resources": []any{"ls"}}}},
	})
	server.listener.Event(adapters.XserverEvent{Type: "permission.asked", Data: json.RawMessage(`{"sessionID":"session","id":"closed-in-gap","action":"edit"}`)})
	log.want(t, "ask edit: ")
	server.listener.Resync()
	log.want(t, "started ", "dropped question", "settled", "ask bash: ls")
}

func TestCatchUpLeavesAnIdleSessionIdleWhenOpencodeListsOnlyOtherSessions(t *testing.T) {
	server, log := driveRouted(t, map[string]any{
		"/message":    map[string]any{"data": []any{}},
		"/active":     map[string]any{"data": []any{map[string]any{"id": "other"}}},
		"/permission": map[string]any{"data": []any{map[string]any{"id": "open", "message": "Run it?"}}},
	})
	server.listener.Resync()
	log.want(t, "ask Run it?")
}

package agent_test

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type fakeDaemonConnection struct{ lines chan wire.Line }

func (f fakeDaemonConnection) Request(_ context.Context, id int64, _ string, _ json.RawMessage) error {
	f.lines <- wire.ReplyLine{Kind: orchd.ReplyLineKind("reply"), Id: orchd.Some(id), Result: json.RawMessage(fmt.Sprintf(`{"id":%d}`, id))}
	return nil
}
func (fakeDaemonConnection) Close() error { return nil }

func TestDaemonLinkFakeConnectionRoutesConcurrentReplies(t *testing.T) {
	lines := make(chan wire.Line)
	link := agent.NewDaemonLinkFixture(agent.DaemonLinkFixture{
		Logger:     logtest.Discard{},
		Connection: fakeDaemonConnection{lines: lines},
		Lines:      lines,
	})
	go link.ReadLines()
	const calls = 50
	var group sync.WaitGroup
	group.Add(calls)
	errors := make(chan error, calls)
	for range calls {
		go func() {
			defer group.Done()
			answer, err := link.RequestOnLink(context.Background(), "ack", json.RawMessage(`{}`))
			if err != nil {
				errors <- err
				return
			}
			var result map[string]int64
			if err := json.Unmarshal(agent.AnswerResult(answer), &result); err != nil {
				errors <- err
				return
			}
			if result["id"] == 0 {
				errors <- client.ErrNoAnswer
			}
		}()
	}
	group.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
}

func TestDaemonLinkCallsReturnErrorWhenConnectionClosesMidCall(t *testing.T) {
	link := agent.NewDaemonLinkFixture(agent.DaemonLinkFixture{
		Logger:     logtest.Discard{},
		Connection: stalledDaemonConnection{},
		Lines:      make(chan wire.Line),
	})
	const calls = 50
	var group sync.WaitGroup
	group.Add(calls)
	errors := make(chan error, calls)
	for range calls {
		go func() {
			defer group.Done()
			_, err := link.RequestOnLink(context.Background(), "ack", json.RawMessage(`{}`))
			if err == nil {
				errors <- client.ErrNoAnswer
			}
		}()
	}
	for link.PendingCount() != calls {
		runtime.Gosched()
	}
	link.Disconnected()
	group.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
}

type stalledDaemonConnection struct{}

func (stalledDaemonConnection) Request(context.Context, int64, string, json.RawMessage) error {
	return nil
}
func (stalledDaemonConnection) Close() error { return nil }

type retryTestSettings struct{ types.SettingsManager }

func (retryTestSettings) Effective() types.TunedSettings { return types.TunedSettings{} }

type droppingLink struct {
	handlers          client.LineHandlers
	closeOnce         sync.Once
	requests          atomic.Int64
	dropFirst         bool
	refuseFirstAttach bool
}

func (l *droppingLink) Request(_ context.Context, id int64, method string, _ json.RawMessage) error {
	count := l.requests.Add(1)
	if l.dropFirst && count == 1 {
		l.closeOnce.Do(func() { l.handlers.OnClose(nil) })
		return client.ErrNoAnswer
	}
	if method == "attach" && l.refuseFirstAttach && count == 1 {
		code := orchd.ErrorCode("NOT_READY")
		l.handlers.OnLine(wire.ErrorLine{Kind: orchd.ErrorLineKind("error"), Id: orchd.Some(id), Error: orchd.RPCError{Code: code}})
		return nil
	}
	result := json.RawMessage(`{"id":"claim-id"}`)
	if method == "attach" {
		result = json.RawMessage(`{"attached":true}`)
	}
	l.handlers.OnLine(wire.ReplyLine{Kind: orchd.ReplyLineKind("reply"), Id: orchd.Some(id), Result: result})
	return nil
}

func (l *droppingLink) Close() error {
	l.closeOnce.Do(func() { l.handlers.OnClose(nil) })
	return nil
}

func TestDaemonLinkReconnectsAfterConnectionDrops(t *testing.T) {
	var mu sync.Mutex
	connections := 0
	link := agent.NewDaemonLinkFixture(agent.DaemonLinkFixture{
		Logger:    logtest.Discard{},
		Settings:  retryTestSettings{},
		Lines:     make(chan wire.Line),
		WaitRetry: func(context.Context, int64) error { return nil },
		Endpoints: func() []client.Endpoint { return []client.Endpoint{client.SocketPath("fake")} },
		OpenLink: func(_ context.Context, _ client.Endpoint, handlers client.LineHandlers) (client.JsonLineLink, error) {
			mu.Lock()
			defer mu.Unlock()
			connections++
			return &droppingLink{handlers: handlers, dropFirst: connections == 1}, nil
		},
	})
	link.Attach(context.Background(), "agent-key", nil, nil)
	waitFor(t, func() bool { return link.Attached() })
	mu.Lock()
	defer mu.Unlock()
	if connections < 2 {
		t.Fatalf("expected reconnect, got %d connections", connections)
	}
	link.Detach()
}

func TestDaemonLinkRetriesAttachAndValidatesClaim(t *testing.T) {
	var connected *droppingLink
	claim := json.RawMessage(`{"id":"expected"}`)
	link := agent.NewDaemonLinkFixture(agent.DaemonLinkFixture{
		Logger:      logtest.Discard{},
		Settings:    retryTestSettings{},
		Lines:       make(chan wire.Line),
		WaitRetry:   func(context.Context, int64) error { return nil },
		Endpoints:   func() []client.Endpoint { return []client.Endpoint{client.SocketPath("fake")} },
		LaunchClaim: &claim,
		OpenLink: func(_ context.Context, _ client.Endpoint, handlers client.LineHandlers) (client.JsonLineLink, error) {
			connected = &droppingLink{handlers: handlers, refuseFirstAttach: true}
			return connected, nil
		},
	})
	link.Attach(context.Background(), "agent-key", nil, nil)
	waitFor(t, func() bool { return !link.Attached() && connected != nil && connected.requests.Load() >= 3 })
	if got := connected.requests.Load(); got != 3 {
		t.Fatalf("expected attach retry and claim, got %d requests", got)
	}
	link.Detach()
}

func waitFor(t *testing.T, predicate func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if predicate() {
			return
		}
		runtime.Gosched()
	}
	t.Fatal("condition was not reached")
}

func TestDaemonLinkAbandonsPendingCallsWhenConnectionCloses(t *testing.T) {
	link := agent.NewDaemonLinkFixture(agent.DaemonLinkFixture{
		Logger: logtest.Discard{},
		Lines:  make(chan wire.Line),
	})
	pending := make(chan agent.BridgeAnswer, 1)
	link.AddPending(1, pending)
	link.Disconnected()
	select {
	case answer := <-pending:
		if len(agent.AnswerResult(answer)) != 0 || agent.AnswerRefused(answer).Set {
			t.Fatalf("unexpected answer: %#v", answer)
		}
	default:
		t.Fatal("pending call was not released")
	}
}

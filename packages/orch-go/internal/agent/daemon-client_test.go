package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type fakeDaemonConnection struct{ link *daemonLink }

func (f fakeDaemonConnection) Request(_ context.Context, id int64, _ string, _ json.RawMessage) error {
	f.link.lines <- wire.ReplyLine{Kind: orchd.ReplyLineKind("reply"), Id: orchd.Some(id), Result: json.RawMessage(fmt.Sprintf(`{"id":%d}`, id))}
	return nil
}
func (fakeDaemonConnection) Close() error { return nil }

func TestDaemonLinkFakeConnectionRoutesConcurrentReplies(t *testing.T) {
	link := &daemonLink{
		logger:  logtest.Discard{},
		pending: make(map[int64]pendingBridgeRequest),
		nextID:  1,
		lines:   make(chan wire.Line),
		closeCh: make(chan struct{}),
	}
	link.link = fakeDaemonConnection{link: link}
	go link.readLines(link.closeCh)
	const calls = 50
	var group sync.WaitGroup
	group.Add(calls)
	errors := make(chan error, calls)
	for range calls {
		go func() {
			defer group.Done()
			answer, err := link.requestOnLink(context.Background(), "ack", json.RawMessage(`{}`))
			if err != nil {
				errors <- err
				return
			}
			var result map[string]int64
			if err := json.Unmarshal(answer.result, &result); err != nil {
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
	link := &daemonLink{logger: logtest.Discard{}, pending: make(map[int64]pendingBridgeRequest), nextID: 1, lines: make(chan wire.Line), closeCh: make(chan struct{})}
	link.link = stalledDaemonConnection{}
	const calls = 50
	var group sync.WaitGroup
	group.Add(calls)
	errors := make(chan error, calls)
	for range calls {
		go func() {
			defer group.Done()
			_, err := link.requestOnLink(context.Background(), "ack", json.RawMessage(`{}`))
			if err == nil {
				errors <- client.ErrNoAnswer
			}
		}()
	}
	for {
		link.mu.Lock()
		ready := len(link.pending) == calls
		link.mu.Unlock()
		if ready {
			break
		}
		runtime.Gosched()
	}
	link.disconnected()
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
	link := &daemonLink{
		logger:   logtest.Discard{},
		settings: retryTestSettings{}, pending: make(map[int64]pendingBridgeRequest), lines: make(chan wire.Line),
		waitRetry: func(context.Context, int64) error { return nil },
		endpoints: func() []client.Endpoint { return []client.Endpoint{client.SocketPath("fake")} },
	}
	var mu sync.Mutex
	connections := 0
	link.openLink = func(_ context.Context, _ client.Endpoint, handlers client.LineHandlers) (client.JsonLineLink, error) {
		mu.Lock()
		defer mu.Unlock()
		connections++
		return &droppingLink{handlers: handlers, dropFirst: connections == 1}, nil
	}
	link.Attach("agent-key", nil, nil)
	waitFor(t, func() bool { return link.Attached() })
	mu.Lock()
	defer mu.Unlock()
	if connections < 2 {
		t.Fatalf("expected reconnect, got %d connections", connections)
	}
	link.Detach()
}

func TestDaemonLinkRetriesAttachAndValidatesClaim(t *testing.T) {
	link := &daemonLink{
		logger:   logtest.Discard{},
		settings: retryTestSettings{}, pending: make(map[int64]pendingBridgeRequest), lines: make(chan wire.Line),
		waitRetry: func(context.Context, int64) error { return nil },
		endpoints: func() []client.Endpoint { return []client.Endpoint{client.SocketPath("fake")} },
	}
	var connected *droppingLink
	link.openLink = func(_ context.Context, _ client.Endpoint, handlers client.LineHandlers) (client.JsonLineLink, error) {
		connected = &droppingLink{handlers: handlers, refuseFirstAttach: true}
		return connected, nil
	}
	claim := json.RawMessage(`{"id":"expected"}`)
	link.launchClaim = &claim
	link.Attach("agent-key", nil, nil)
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
	link := &daemonLink{logger: logtest.Discard{}, pending: make(map[int64]pendingBridgeRequest), lines: make(chan wire.Line), closeCh: make(chan struct{})}
	pending := pendingBridgeRequest{result: make(chan bridgeAnswer, 1)}
	link.pending[1] = pending
	link.disconnected()
	select {
	case answer := <-pending.result:
		if len(answer.result) != 0 || answer.refused.Set {
			t.Fatalf("unexpected answer: %#v", answer)
		}
	default:
		t.Fatal("pending call was not released")
	}
}

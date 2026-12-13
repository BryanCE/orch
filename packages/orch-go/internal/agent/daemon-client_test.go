package agent

import (
	"context"
	"encoding/json"
	"runtime"
	"sync"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type fakeDaemonConnection struct{ link *DaemonLink }

func (f fakeDaemonConnection) Request(_ context.Context, id int64, _ string, _ any) bool {
	f.link.lines <- orchd.ReplyLine{Kind: orchd.ReplyLineKind("reply"), Id: &id, Result: map[string]any{"id": id}}
	return true
}
func (fakeDaemonConnection) Close() {}

func TestDaemonLinkFakeConnectionRoutesConcurrentReplies(t *testing.T) {
	link := &DaemonLink{
		pending: make(map[int64]pendingBridgeRequest),
		nextID:  1,
		lines:   make(chan any),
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
	link := &DaemonLink{pending: make(map[int64]pendingBridgeRequest), nextID: 1, lines: make(chan any), closeCh: make(chan struct{})}
	link.link = stalledDaemonConnection{}
	const calls = 50
	var group sync.WaitGroup
	group.Add(calls)
	errors := make(chan error, calls)
	for range calls {
		go func() {
			defer group.Done()
			_, err := link.requestOnLink(context.Background(), "ack", json.RawMessage(`{}`))
			if err == nil { errors <- client.ErrNoAnswer }
		}()
	}
	for {
		link.mu.Lock()
		ready := len(link.pending) == calls
		link.mu.Unlock()
		if ready { break }
		runtime.Gosched()
	}
	link.disconnected()
	group.Wait()
	close(errors)
	for err := range errors { t.Error(err) }
}

type stalledDaemonConnection struct{}
func (stalledDaemonConnection) Request(context.Context, int64, string, any) bool { return true }
func (stalledDaemonConnection) Close() {}

func TestDaemonLinkAbandonsPendingCallsWhenConnectionCloses(t *testing.T) {
	link := &DaemonLink{pending: make(map[int64]pendingBridgeRequest), lines: make(chan any), closeCh: make(chan struct{})}
	pending := pendingBridgeRequest{result: make(chan bridgeAnswer, 1)}
	link.pending[1] = pending
	link.disconnected()
	select {
	case answer := <-pending.result:
		if len(answer.result) != 0 || answer.refused != nil {
			t.Fatalf("unexpected answer: %#v", answer)
		}
	default:
		t.Fatal("pending call was not released")
	}
}

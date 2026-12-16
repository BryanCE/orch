package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// replyWait bounds how long a test waits for one reply, so a stuck reader fails the test instead of hanging it.
const replyWait = 5 * time.Second

// linkRecord is what a link did, as the TypeScript case records it: whether it opened, whether its request was
// written, the server lines it handed over, and how many times it closed.
type linkRecord struct {
	Opened    bool  `json:"opened"`
	Requested bool  `json:"requested"`
	Received  []any `json:"received"`
	Closes    int   `json:"closes"`
}

// runLink opens a link to the endpoint, sends one request, waits for its reply, and closes the link.
func runLink(t *testing.T, endpoint client.Endpoint) linkRecord {
	t.Helper()
	ctx := t.Context()
	var mu sync.Mutex
	record := linkRecord{Received: []any{}}
	arrived := make(chan struct{}, 1)
	link, err := client.OpenJsonLineLink(ctx, endpoint, client.LineHandlers{
		OnLine: func(line wire.Line) {
			mu.Lock()
			record.Received = append(record.Received, line)
			mu.Unlock()
			select {
			case arrived <- struct{}{}:
			default:
			}
		},
		OnClose: func(error) {
			mu.Lock()
			record.Closes++
			mu.Unlock()
		},
	})
	if errors.Is(err, client.ErrNoAnswer) {
		return record
	}
	if err != nil {
		t.Fatal(err)
	}
	record.Opened = true
	record.Requested = link.Request(ctx, 1, "daemon-status", nil) == nil
	select {
	case <-arrived:
	case <-time.After(replyWait):
	}
	if err := link.Close(); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	return record
}

// replyRouter is the caller side of one link. The link's reader goroutine hands each reply to the call waiting for its
// id over a channel, and a close releases every call still waiting.
type replyRouter struct {
	mu       sync.Mutex
	waiting  map[int64]chan orchd.ServerLineReply
	released bool
}

func newReplyRouter() *replyRouter {
	return &replyRouter{waiting: map[int64]chan orchd.ServerLineReply{}}
}

// deliver hands a reply to the call waiting for its id.
func (r *replyRouter) deliver(line wire.Line) {
	var replyLine wire.ReplyLine
	switch held := line.(type) {
	case wire.ReplyLine:
		replyLine = held
	case wire.ErrorLine, wire.DeliveryLine, wire.EventLine, wire.MonitorLine, wire.ScreenLine, wire.SnapshotRequiredLine:
		return
	}
	if !replyLine.Id.Set {
		return
	}
	r.mu.Lock()
	ch, found := r.waiting[replyLine.Id.Value]
	delete(r.waiting, replyLine.Id.Value)
	r.mu.Unlock()
	if found {
		ch <- orchd.ServerLineReply(replyLine)
	}
}

// release ends every call still waiting: each channel closes, so each call returns an error. A call that starts after
// the release returns one at once.
func (r *replyRouter) release(error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.released = true
	for id, ch := range r.waiting {
		close(ch)
		delete(r.waiting, id)
	}
}

// call sends one request on the link and waits for its reply, or returns an error when the link is gone or ctx ends.
func (r *replyRouter) call(ctx context.Context, link client.JsonLineLink, id int64) (orchd.ServerLineReply, error) {
	ch := make(chan orchd.ServerLineReply, 1)
	r.mu.Lock()
	if r.released {
		r.mu.Unlock()
		return orchd.ServerLineReply{}, client.ErrNoAnswer
	}
	r.waiting[id] = ch
	r.mu.Unlock()
	if link.Request(ctx, id, "daemon-status", nil) != nil {
		r.forget(id)
		return orchd.ServerLineReply{}, client.ErrNoAnswer
	}
	select {
	case reply, ok := <-ch:
		if !ok {
			return orchd.ServerLineReply{}, client.ErrNoAnswer
		}
		return reply, nil
	case <-ctx.Done():
		r.forget(id)
		return orchd.ServerLineReply{}, ctx.Err()
	}
}

func (r *replyRouter) forget(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.waiting, id)
}

// TestSocketParity runs each case the TypeScript socket script recorded against the same fake, and compares what the Go
// client returned and sent with the recording.
func TestSocketParity(t *testing.T) {
	base := clienttest.Dir(t)
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/socket.ts") {
		checkSocketCall(t, call, base)
	}
}

func checkSocketCall(t *testing.T, call parity.Call, base string) {
	ctx := t.Context()
	switch call.Fn {
	case "readPortFile":
		dir, _ := setUp(t, base, call)
		sameScrubbed(t, call, base, client.ReadPortFile(types.OrchDir(dir)))
	case "daemonEndpoints":
		dir, _ := setUp(t, base, call)
		sameScrubbed(t, call, base, client.DaemonEndpoints(types.OrchDir(dir)))
	case "requestJsonLine":
		checkRequestJsonLine(t, call, base)
	case "requestOnce":
		dir, fake := setUp(t, base, call)
		params := parity.Arg[json.RawMessage](t, call, 1)
		value, err := client.RelayOnce(ctx, types.OrchDir(dir), "report-status", params, parity.Arg[int64](t, call, 2))
		sameScrubbed(t, call, base, withSent{Value: outcome(value, err), Sent: sentOf(t, fake)})
	case "reportOnce":
		dir, fake := setUp(t, base, call)
		params := parity.Arg[wire.ReportStatusParams](t, call, 1)
		accepted, err := client.ReportOnce(ctx, types.OrchDir(dir), wire.ReportStatusCall(params), parity.Arg[int64](t, call, 2))
		sameScrubbed(t, call, base, withSent{Value: outcome(accepted, err), Sent: sentOf(t, fake)})
	case "reportUntilAccepted":
		checkReportUntilAccepted(t, call, base)
	case "requestOutcome":
		dir, fake := setUp(t, base, call)
		params := parity.Arg[wire.ReportStatusParams](t, call, 1)
		answer, err := client.RequestOutcome(ctx, types.OrchDir(dir), wire.ReportStatusCall(params), parity.Arg[int64](t, call, 2))
		sameScrubbed(t, call, base, withSent{Value: answerValue(answer, err), Sent: sentOf(t, fake)})
	case "openJsonLineLink":
		_, fake := setUp(t, base, call)
		endpoint := client.SocketPath(inBase(parity.Arg[string](t, call, 1), base))
		record := runLink(t, endpoint)
		sameScrubbed(t, call, base, withSent{Value: record, Sent: sentOf(t, fake)})
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

func checkRequestJsonLine(t *testing.T, call parity.Call, base string) {
	_, fake := setUp(t, base, call)
	endpoint := client.SocketPath(inBase(parity.Arg[string](t, call, 1), base))
	payload, err := orchjson.Stringify(struct {
		ID     int    `json:"id"`
		Method string `json:"method"`
	}{ID: 1, Method: "daemon-status"}, false)
	if err != nil {
		t.Fatal(err)
	}
	value, err := client.RequestJsonLine(t.Context(), endpoint, json.RawMessage(payload), parity.Arg[int64](t, call, 2))
	sameScrubbed(t, call, base, withSent{Value: outcome(value, err), Sent: sentOf(t, fake)})
}

func checkReportUntilAccepted(t *testing.T, call parity.Call, base string) {
	dir, fake := setUp(t, base, call)
	params := parity.Arg[wire.ReportStatusParams](t, call, 1)
	// The reporter the TypeScript case passes: the report's key, and a caller with pid 1 and no launch or session.
	reporter := client.Reporter{Key: params.Key, Caller: orchd.Caller{Pid: 1}}
	accepted, err := client.ReportUntilAccepted(t.Context(), types.OrchDir(dir), reporter, wire.ReportStatusCall(params), parity.Arg[client.ReportTiming](t, call, 2))
	if err != nil {
		sameScrubbed(t, call, base, outcome(accepted, err))
		return
	}
	sameScrubbed(t, call, base, withSent{Value: outcome(accepted, nil), Sent: sentOf(t, fake)})
}

// TestLinkFiftyConcurrentCalls has fifty goroutines call at once on one connection. The reader goroutine hands each
// reply to the call waiting for its id, so each call gets its own reply.
func TestLinkFiftyConcurrentCalls(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), replyWait)
	defer cancel()
	dir := clienttest.Dir(t)
	clienttest.Serve(t, dir, clienttest.ModeAccept, "unix")
	router := newReplyRouter()
	link, err := client.OpenJsonLineLink(ctx, client.SocketPath(filepath.Join(dir, orchd.DaemonFilesSocket)), client.LineHandlers{OnLine: router.deliver, OnClose: router.release})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := link.Close(); err != nil {
			t.Error(err)
		}
	}()
	const callers = 50
	var wg sync.WaitGroup
	failures := make(chan error, callers)
	for i := 1; i <= callers; i++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			reply, err := router.call(ctx, link, id)
			if err != nil {
				failures <- fmt.Errorf("call %d: %w", id, err)
				return
			}
			if !reply.Id.Set || reply.Id.Value != id {
				failures <- fmt.Errorf("call %d got the reply to another call", id)
			}
		}(int64(i))
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}

// TestLinkServerClosesMidCall has the server close the connection on the first request. Every call still waiting then
// returns an error, and so does every call made after the close.
func TestLinkServerClosesMidCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), replyWait)
	defer cancel()
	dir := clienttest.Dir(t)
	clienttest.Serve(t, dir, clienttest.ModeClose, "unix")
	router := newReplyRouter()
	link, err := client.OpenJsonLineLink(ctx, client.SocketPath(filepath.Join(dir, orchd.DaemonFilesSocket)), client.LineHandlers{OnLine: router.deliver, OnClose: router.release})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := link.Close(); err != nil {
			t.Error(err)
		}
	}()
	const callers = 50
	var wg sync.WaitGroup
	results := make(chan error, callers)
	for i := 1; i <= callers; i++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			_, err := router.call(ctx, link, id)
			results <- err
		}(int64(i))
	}
	wg.Wait()
	close(results)
	count := 0
	for err := range results {
		count++
		if err == nil {
			t.Error("a call on a closed link returned no error")
		}
	}
	if count != callers {
		t.Errorf("%d calls returned, want %d", count, callers)
	}
}

// TestRelayOnceServerClosesMidCall has the server close the connection on the request: RelayOnce returns ErrNoAnswer.
func TestRelayOnceServerClosesMidCall(t *testing.T) {
	dir := clienttest.Dir(t)
	clienttest.Serve(t, dir, clienttest.ModeClose, "unix")
	_, err := client.RelayOnce(t.Context(), types.OrchDir(dir), "daemon-status", nil, replyWait.Milliseconds())
	if !errors.Is(err, client.ErrNoAnswer) {
		t.Fatalf("RelayOnce returned %v, want ErrNoAnswer", err)
	}
}

// answerValue is what a requestOutcome case records: the kind the request ended as, with the result when orchd answered,
// or the error the call returned.
func answerValue(answer client.RequestAnswer, err error) any {
	if err != nil {
		return map[string]string{"error": err.Error()}
	}
	value := map[string]any{"kind": string(answer.Held.Kind())}
	if result, ok := client.AnsweredResult(answer.Held); ok {
		value["result"] = result
	}
	return value
}

// TestRequestOutcomeAnswered has the daemon accept the request: the outcome carries the result it answered with.
func TestRequestOutcomeAnswered(t *testing.T) {
	dir := clienttest.Dir(t)
	clienttest.Serve(t, dir, clienttest.ModeAccept, "unix")
	answer, err := client.RequestOutcome(t.Context(), types.OrchDir(dir), wire.ReportStatusCall(wire.ReportStatusParams{}), replyWait.Milliseconds())
	if err != nil {
		t.Fatal(err)
	}
	var answered client.RequestAnswered
	switch held := answer.Held.(type) {
	case client.RequestAnswered:
		answered = held
	default:
		t.Fatalf("requestOutcome returned %T, want RequestAnswered", answer)
	}
	if answered.Result == nil {
		t.Fatal("RequestAnswered carries no result")
	}
}

// TestRequestOutcomeRefused has the daemon refuse the request with an error line: the outcome is a refusal, not an
// unreachable daemon.
func TestRequestOutcomeRefused(t *testing.T) {
	dir := clienttest.Dir(t)
	clienttest.Serve(t, dir, clienttest.ModeRefuse, "unix")
	answer, err := client.RequestOutcome(t.Context(), types.OrchDir(dir), wire.ReportStatusCall(wire.ReportStatusParams{}), replyWait.Milliseconds())
	if err != nil {
		t.Fatal(err)
	}
	switch answer.Held.(type) {
	case client.RequestRefused:
	default:
		t.Fatalf("requestOutcome returned %T, want RequestRefused", answer)
	}
}

// TestRequestOutcomeUnreachable has no endpoint in the orch dir: the outcome is unreachable, not an error.
func TestRequestOutcomeUnreachable(t *testing.T) {
	dir := clienttest.Dir(t)
	answer, err := client.RequestOutcome(t.Context(), types.OrchDir(dir), wire.ReportStatusCall(wire.ReportStatusParams{}), replyWait.Milliseconds())
	if err != nil {
		t.Fatal(err)
	}
	switch answer.Held.(type) {
	case client.RequestUnreachable:
	default:
		t.Fatalf("requestOutcome returned %T, want RequestUnreachable", answer)
	}
}

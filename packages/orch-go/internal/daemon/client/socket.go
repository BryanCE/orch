package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ErrNoAnswer is the outcome of a dial or request orchd did not answer: nothing listened, the connection closed before a
// reply, or the budget ran out. The TypeScript returns undefined for the same outcomes.
var ErrNoAnswer = errors.New("orchd did not answer")

// Endpoint is where orchd listens: a unix socket path or a loopback TCP port.
type Endpoint interface {
	endpoint()
}

// SocketPath is the path of orchd's unix socket.
type SocketPath string

// tcpPort is the loopback TCP port orchd advertises.
type tcpPort int64

func (SocketPath) endpoint() {}

func (tcpPort) endpoint() {}

// openConnection opens a connection to a unix socket path or a loopback TCP port. The dial stops when ctx ends.
func openConnection(ctx context.Context, endpoint Endpoint) (net.Conn, error) {
	var dialer net.Dialer
	switch target := endpoint.(type) {
	case SocketPath:
		return dialer.DialContext(ctx, "unix", string(target))
	case tcpPort:
		return dialer.DialContext(ctx, "tcp", net.JoinHostPort(orchd.NetworkLoopbackHost, strconv.FormatInt(int64(target), 10)))
	}
	return nil, ErrNoAnswer
}

// readPortFile reads the loopback TCP port orchd advertises in its port file, or nil when the file is absent,
// unparseable, or holds an out-of-range port.
func readPortFile(orchDir types.OrchDir) *int64 {
	return readPortPath(DaemonRuntimeFiles(orchDir).Port)
}

// DaemonEndpoints lists where orchd listens: its unix socket when the socket file exists, then its TCP port when one is
// advertised.
func DaemonEndpoints(orchDir types.OrchDir) []Endpoint {
	endpoints := []Endpoint{}
	socket := DaemonRuntimeFiles(orchDir).Socket
	if _, err := os.Stat(socket); err == nil {
		endpoints = append(endpoints, SocketPath(socket))
	}
	if port := readPortFile(orchDir); port != nil {
		endpoints = append(endpoints, tcpPort(*port))
	}
	return endpoints
}

// ReportTiming is how long one report may take, how long the wait for its acceptance runs, and how often it is sent
// again in between, all in milliseconds.
type ReportTiming struct {
	TimeoutMs int64 `json:"timeoutMs"`
	WaitMs    int64 `json:"waitMs"`
	PollMs    int64 `json:"pollMs"`
}

// Reporter is who sends a report: the agent key it is reported under, and the caller's credential.
type Reporter struct {
	Key    string
	Caller orchd.Caller
}

// ReportUntilAccepted sends one report until orchd accepts it or the wait runs out. A session can start before the spawn
// that launched it has registered the agent, so the report first holds one agent-wait request for the agent's row, then
// sends the report once. A refusal is an answer, so it returns false at once.
func ReportUntilAccepted[R any](ctx context.Context, now func() time.Time, orchDir types.OrchDir, reporter Reporter, call wire.Call[R], timing ReportTiming) (bool, error) {
	registered, err := orchd.NewWaitUntilRegistered(orchd.WaitUntilRegistered{Kind: orchd.Registered})
	if err != nil {
		return false, err
	}
	deadline := now().Add(time.Duration(timing.WaitMs) * time.Millisecond)
	wait := wire.AgentWaitCall(wire.AgentWaitParams{Caller: reporter.Caller, Target: reporter.Key, Until: registered, TimeoutMs: timing.WaitMs})
	waited, err := untilReached(ctx, now, deadline, timing.PollMs, func() (requestAnswer, error) {
		return requestOutcome(ctx, orchDir, wait, timing.WaitMs+timing.TimeoutMs)
	}, orchdAnswered)
	if err != nil {
		return false, err
	}
	answered, ok := answeredResult(waited)
	if !ok {
		return false, nil
	}
	var result wire.AgentWaitResult
	if err := json.Unmarshal(answered, &result); err != nil {
		return false, err
	}
	if !result.Reached {
		return false, nil
	}
	reported, err := untilReached(ctx, now, deadline, timing.PollMs, func() (requestAnswer, error) {
		return requestOutcome(ctx, orchDir, call, timing.TimeoutMs)
	}, orchdAnswered)
	if err != nil {
		return false, err
	}
	_, accepted := answeredResult(reported)
	return accepted, nil
}

// ReportOnce sends one report to the daemon, trying its unix socket before its TCP port. It reports whether the daemon
// accepted it.
func ReportOnce[R any](ctx context.Context, orchDir types.OrchDir, call wire.Call[R], timeoutMs int64) (bool, error) {
	answer, err := requestOutcome(ctx, orchDir, call, timeoutMs)
	if err != nil {
		return false, err
	}
	_, accepted := answeredResult(answer)
	return accepted, nil
}

// requestOutcomeKind names how one request to the daemon ended.
type requestOutcomeKind string

const (
	requestOutcomeKindResult      requestOutcomeKind = "result"
	requestOutcomeKindRefused     requestOutcomeKind = "refused"
	requestOutcomeKindUnreachable requestOutcomeKind = "unreachable"
)

// requestAnswer is how one request to the daemon ended: its typed result, a refusal, or no endpoint answering.
type requestAnswer interface {
	Kind() requestOutcomeKind
	isRequestAnswer()
}

func (requestAnswered) isRequestAnswer()    {}
func (requestRefused) isRequestAnswer()     {}
func (requestUnreachable) isRequestAnswer() {}

// answeredResult is the result orchd answered with, and false for a refusal or no endpoint answering.
func answeredResult(answer requestAnswer) (json.RawMessage, bool) {
	switch held := answer.(type) {
	case requestAnswered:
		return held.Result, true
	case requestRefused, requestUnreachable:
	}
	return nil, false
}

// requestAnswered is the result orchd answered the request with.
type requestAnswered struct {
	Result json.RawMessage
}

// Kind identifies an answer that carries the daemon's result.
func (requestAnswered) Kind() requestOutcomeKind { return requestOutcomeKindResult }

// requestRefused is an answer orchd refused with an error line.
type requestRefused struct{}

// Kind identifies a request orchd refused.
func (requestRefused) Kind() requestOutcomeKind { return requestOutcomeKindRefused }

// requestUnreachable says no endpoint answered the request.
type requestUnreachable struct{}

// Kind identifies a request no endpoint answered.
func (requestUnreachable) Kind() requestOutcomeKind { return requestOutcomeKindUnreachable }

// requestOutcome sends one call to the daemon, trying its unix socket before its TCP port, and says how it ended: its
// typed result, a refusal it answered with an error line, or requestUnreachable when no endpoint answered. It returns an
// error only when the request cannot be encoded or the result is not its schema.
func requestOutcome[R any](ctx context.Context, orchDir types.OrchDir, call wire.Call[R], timeoutMs int64) (requestAnswer, error) {
	params, err := wire.CallParams(call)
	if err != nil {
		return nil, err
	}
	return sendRequest(ctx, orchDir, call.Method(), params, timeoutMs)
}

// sendRequest is the one send of every request to the daemon: a typed call, or a relayed line.
func sendRequest(ctx context.Context, orchDir types.OrchDir, method string, params json.RawMessage, timeoutMs int64) (requestAnswer, error) {
	const id int64 = 1
	encoded, err := encodeRequestLine(id, method, params)
	if err != nil {
		return nil, err
	}
	for _, endpoint := range DaemonEndpoints(orchDir) {
		raw, err := requestEncodedLine(ctx, endpoint, encoded, timeoutMs)
		if errors.Is(err, ErrNoAnswer) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var reply orchd.ServerLineReply
		switch line := wire.DecodeLine(raw).(type) {
		case wire.ReplyLine:
			reply = orchd.ServerLineReply(line)
		case wire.ErrorLine:
			return requestRefused{}, nil
		case wire.DeliveryLine, wire.EventLine, wire.MonitorLine, wire.ScreenLine, wire.SnapshotRequiredLine:
			return nil, fmt.Errorf("unexpected daemon line type %T", line)
		}
		if !reply.Id.Set || reply.Id.Value != id {
			return requestRefused{}, nil
		}
		result, err := wire.DaemonResult(method, reply.Result, wire.Protocol())
		if err != nil {
			return nil, err
		}
		return requestAnswered{Result: result}, nil
	}
	return requestUnreachable{}, nil
}

// orchdAnswered is true for every answer orchd gave, a refusal included. Only an unreachable endpoint is not an answer.
func orchdAnswered(answer requestAnswer) bool {
	return answer.Kind() != requestOutcomeKindUnreachable
}

// untilReached sends one attempt at a time until reached takes an outcome or deadline passes, and returns the last
// outcome. Attempts are pollMs apart: nothing that answers can wake an attempt that found no one, so it is tried again.
func untilReached[T any](ctx context.Context, now func() time.Time, deadline time.Time, pollMs int64, send func() (T, error), reached func(T) bool) (T, error) {
	for {
		outcome, err := send()
		if err != nil {
			var zero T
			return zero, err
		}
		if reached(outcome) || !now().Before(deadline) {
			return outcome, nil
		}
		if err := shared.SleepWithin(ctx, pollMs); err != nil {
			var zero T
			return zero, err
		}
	}
}

// requestTry is one attempt at a request, with the result decoded when orchd answered it.
type requestTry[T any] struct {
	kind   requestOutcomeKind
	result T
}

// RequestUntilAnswered sends one request to orchd until it answers with a result accept takes, or the deadline (epoch
// milliseconds) passes. A refusal is an answer and ends the wait without a result. It returns nil when no accepted
// result came in time.
func RequestUntilAnswered[R any](ctx context.Context, now func() time.Time, orchDir types.OrchDir, call wire.Call[R], deadline int64, timeoutMs int64, pollMs int64, accept func(R) bool) (*R, error) {
	attempt, err := untilReached(ctx, now, time.UnixMilli(deadline), pollMs, func() (requestTry[R], error) {
		answer, err := requestOutcome(ctx, orchDir, call, timeoutMs)
		if err != nil {
			return requestTry[R]{}, err
		}
		answered, ok := answeredResult(answer)
		if !ok {
			return requestTry[R]{kind: answer.Kind()}, nil
		}
		result, err := wire.DecodeResult[R](call.Method(), answered)
		if err != nil {
			return requestTry[R]{}, err
		}
		return requestTry[R]{kind: requestOutcomeKindResult, result: result}, nil
	}, func(tried requestTry[R]) bool {
		return tried.kind == requestOutcomeKindRefused || (tried.kind == requestOutcomeKindResult && accept(tried.result))
	})
	if err != nil {
		return nil, err
	}
	if attempt.kind == requestOutcomeKindResult && accept(attempt.result) {
		return &attempt.result, nil
	}
	return nil, nil
}

// RelayOnce sends one request line a harness bridge forwards, trying the daemon's unix socket before its TCP port. It
// returns the result as the daemon answered it, or ErrNoAnswer when the daemon refused or did not reply.
func RelayOnce(ctx context.Context, orchDir types.OrchDir, method types.RpcMethod, params json.RawMessage, timeoutMs int64) (json.RawMessage, error) {
	answer, err := sendRequest(ctx, orchDir, string(method), params, timeoutMs)
	if err != nil {
		return nil, err
	}
	answered, ok := answeredResult(answer)
	if !ok {
		return nil, ErrNoAnswer
	}
	return answered, nil
}

// JsonLineLink is a newline-framed connection that stays open until either side closes it.
type JsonLineLink interface {
	// Request writes one typed daemon request. The error says why it was not sent.
	Request(ctx context.Context, id int64, method string, params json.RawMessage) error
	// Close closes the connection, calls the close handler once, and returns the error the close met.
	Close() error
}

// LineHandlers receives what a link carries: each server line, and the close of the connection.
type LineHandlers struct {
	OnLine func(line wire.Line)
	// OnClose is told the connection ended, with the error closing it met, or nil.
	OnClose func(err error)
}

// OpenJsonLineLink opens a newline-framed connection that remains open until either side closes it. The reader of its
// lines is one goroutine per connection; each line reaches OnLine from that goroutine. It returns ErrNoAnswer when
// nothing accepted the dial.
func OpenJsonLineLink(ctx context.Context, endpoint Endpoint, handlers LineHandlers) (*lineLink, error) {
	conn, err := openConnection(ctx, endpoint)
	if err != nil {
		return nil, ErrNoAnswer
	}
	link := &lineLink{conn: conn, handlers: handlers}
	go decodeScan(conn, handlers.OnLine, link.closeOnce)
	return link, nil
}

// RequestJsonLine connects once, writes the payload as one JSON line, and returns the first response line with its
// trailing newline stripped. It returns ErrNoAnswer on a connect or socket error, on the end of the stream before a full
// line, or when timeoutMs elapses.
func RequestJsonLine(ctx context.Context, endpoint Endpoint, payload json.RawMessage, timeoutMs int64) (string, error) {
	return requestEncodedLine(ctx, endpoint, string(payload)+"\n", timeoutMs)
}

// requestEncodedLine connects once, writes the encoded line, and returns the first response line. The connection is
// closed when the budget runs out or ctx ends.
func requestEncodedLine(ctx context.Context, endpoint Endpoint, encoded string, timeoutMs int64) (answer string, err error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()
	conn, err := openConnection(ctx, endpoint)
	if err != nil {
		return "", ErrNoAnswer
	}
	// When ctx ends first, its hook closes the connection to unblock the read and hands over the error.
	hookClosed := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() { hookClosed <- closeConn(conn, nil) })
	defer func() {
		if stop() {
			err = closeConn(conn, err)
			return
		}
		err = errors.Join(err, <-hookClosed)
	}()
	if _, err := io.WriteString(conn, encoded); err != nil {
		return "", ErrNoAnswer
	}
	raw, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", ErrNoAnswer
	}
	return strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r"), nil
}

// encodeRequestLine encodes one request line. Absent params are left out of the line.
func encodeRequestLine(id int64, method string, params json.RawMessage) (string, error) {
	var compact bytes.Buffer
	if len(params) != 0 {
		if err := json.Compact(&compact, params); err != nil {
			return "", err
		}
	}
	return wire.EncodeRequest(id, method, compact.Bytes(), orchd.Optional[string]{}), nil
}

// lineLink is the connection behind a JsonLineLink. Writes from any goroutine are safe: each request is one write.
type lineLink struct {
	conn     net.Conn
	handlers LineHandlers
	mu       sync.Mutex
	closed   bool
	// closeErr is what closing the connection met.
	closeErr error
}

// Request writes one typed daemon request. It fails when ctx has ended, the link is closed, the
// params do not encode, or the write fails; a failed write closes the link.
func (l *lineLink) Request(ctx context.Context, id int64, method string, params json.RawMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if l.isClosed() {
		return ErrNoAnswer
	}
	encoded, err := encodeRequestLine(id, method, params)
	if err != nil {
		return fmt.Errorf("encode %s request: %w", method, err)
	}
	if _, err := io.WriteString(l.conn, encoded); err != nil {
		l.closeOnce()
		return errors.Join(fmt.Errorf("write %s request: %w", method, err), l.closedWith())
	}
	return nil
}

// Close closes the connection and returns the error the close met.
func (l *lineLink) Close() error {
	l.closeOnce()
	return l.closedWith()
}

// closedWith is the error closing the connection met.
func (l *lineLink) closedWith() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closeErr
}

func (l *lineLink) isClosed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closed
}

// closeOnce closes the connection and calls the close handler, the first time only.
func (l *lineLink) closeOnce() {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	l.closed = true
	l.mu.Unlock()
	err := closeConn(l.conn, nil)
	l.mu.Lock()
	l.closeErr = err
	l.mu.Unlock()
	if l.handlers.OnClose != nil {
		l.handlers.OnClose(err)
	}
}

package client

import (
	"bufio"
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

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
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

// TCPPort is the loopback TCP port orchd advertises.
type TCPPort int64

func (SocketPath) endpoint() {}

func (TCPPort) endpoint() {}

// OpenConnection opens a connection to a unix socket path or a loopback TCP port. The dial stops when ctx ends.
func OpenConnection(ctx context.Context, endpoint Endpoint) (net.Conn, error) {
	var dialer net.Dialer
	switch target := endpoint.(type) {
	case SocketPath:
		return dialer.DialContext(ctx, "unix", string(target))
	case TCPPort:
		return dialer.DialContext(ctx, "tcp", net.JoinHostPort(orchd.NetworkLoopbackHost, strconv.FormatInt(int64(target), 10)))
	}
	return nil, ErrNoAnswer
}

// ReadPortFile reads the loopback TCP port orchd advertises in its port file, or nil when the file is absent,
// unparseable, or holds an out-of-range port.
func ReadPortFile(orchDir types.OrchDir) *int64 {
	return ReadPortPath(DaemonRuntimeFiles(orchDir).Port)
}

// DaemonEndpoints lists where orchd listens: its unix socket when the socket file exists, then its TCP port when one is
// advertised.
func DaemonEndpoints(orchDir types.OrchDir) []Endpoint {
	endpoints := []Endpoint{}
	socket := DaemonRuntimeFiles(orchDir).Socket
	if _, err := os.Stat(socket); err == nil {
		endpoints = append(endpoints, SocketPath(socket))
	}
	if port := ReadPortFile(orchDir); port != nil {
		endpoints = append(endpoints, TCPPort(*port))
	}
	return endpoints
}

// ReportMethod is a report an agent sends the daemon until the daemon accepts it.
type ReportMethod string

const (
	ReportMethodReportStatus       ReportMethod = "report-status"
	ReportMethodReportResult       ReportMethod = "report-result"
	ReportMethodReportPrompt       ReportMethod = "report-prompt"
	ReportMethodReportHarnessEvent ReportMethod = "report-harness-event"
	ReportMethodQuestion           ReportMethod = "question"
)

// Valid reports whether the method is one of the report methods.
func (m ReportMethod) Valid() bool {
	switch m {
	case ReportMethodReportStatus, ReportMethodReportResult, ReportMethodReportPrompt, ReportMethodReportHarnessEvent, ReportMethodQuestion:
		return true
	default:
		return false
	}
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
	Caller identity.CallerCredentialData
}

// ReportUntilAccepted sends one report until orchd accepts it or the wait runs out. A session can start before the spawn
// that launched it has registered the agent, so the report first holds one agent-wait request for the agent's row, then
// sends the report once. A refusal is an answer, so it returns false at once.
func ReportUntilAccepted(ctx context.Context, orchDir types.OrchDir, reporter Reporter, method ReportMethod, params any, timing ReportTiming) (bool, error) {
	registered, err := orchd.NewWaitUntilRegistered(orchd.WaitUntilRegistered{Kind: orchd.Registered})
	if err != nil {
		return false, err
	}
	deadline := time.Now().Add(time.Duration(timing.WaitMs) * time.Millisecond)
	waitParams := struct {
		Caller struct {
			Launch  *string              `json:"launch"`
			Session *orchd.CallerSession `json:"session"`
			Pid     int64                `json:"pid"`
		} `json:"caller"`
		Target    string          `json:"target"`
		Until     orchd.WaitUntil `json:"until"`
		TimeoutMs int64           `json:"timeoutMs"`
	}{
		Caller: struct {
			Launch  *string              `json:"launch"`
			Session *orchd.CallerSession `json:"session"`
			Pid     int64                `json:"pid"`
		}{
			Launch:  reporter.Caller.Launch,
			Session: reporter.Caller.Session,
			Pid:     int64(reporter.Caller.Pid),
		},
		Target:    reporter.Key,
		Until:     registered,
		TimeoutMs: timing.WaitMs,
	}
	waited, err := UntilReached(ctx, deadline, timing.PollMs, func() (RequestAnswer, error) {
		return RequestOutcome(ctx, orchDir, "agent-wait", waitParams, timing.WaitMs+timing.TimeoutMs)
	}, orchdAnswered)
	if err != nil {
		return false, err
	}
	answered, ok := waited.(RequestAnswered)
	if !ok {
		return false, nil
	}
	var result wire.AgentWaitResult
	if err := json.Unmarshal(answered.Result, &result); err != nil {
		return false, err
	}
	if !result.Reached {
		return false, nil
	}
	reported, err := UntilReached(ctx, deadline, timing.PollMs, func() (RequestAnswer, error) {
		return RequestOutcome(ctx, orchDir, string(method), params, timing.TimeoutMs)
	}, orchdAnswered)
	if err != nil {
		return false, err
	}
	_, accepted := reported.(RequestAnswered)
	return accepted, nil
}

// ReportOnce sends one report to the daemon, trying its unix socket before its TCP port. It reports whether the daemon
// accepted it.
func ReportOnce(ctx context.Context, orchDir types.OrchDir, method ReportMethod, params any, timeoutMs int64) (bool, error) {
	answer, err := RequestOutcome(ctx, orchDir, string(method), params, timeoutMs)
	if err != nil {
		return false, err
	}
	_, accepted := answer.(RequestAnswered)
	return accepted, nil
}

// RequestOutcomeKind names how one request to the daemon ended.
type RequestOutcomeKind string

const (
	RequestOutcomeKindResult      RequestOutcomeKind = "result"
	RequestOutcomeKindRefused     RequestOutcomeKind = "refused"
	RequestOutcomeKindUnreachable RequestOutcomeKind = "unreachable"
)

// RequestAnswer is how one request to the daemon ended: its typed result, a refusal, or no endpoint answering.
type RequestAnswer interface {
	Kind() RequestOutcomeKind
}

// RequestAnswered is the result orchd answered the request with.
type RequestAnswered struct {
	Result json.RawMessage
}

// Kind identifies an answer that carries the daemon's result.
func (RequestAnswered) Kind() RequestOutcomeKind { return RequestOutcomeKindResult }

// RequestRefused is an answer orchd refused with an error line.
type RequestRefused struct{}

// Kind identifies a request orchd refused.
func (RequestRefused) Kind() RequestOutcomeKind { return RequestOutcomeKindRefused }

// RequestUnreachable says no endpoint answered the request.
type RequestUnreachable struct{}

// Kind identifies a request no endpoint answered.
func (RequestUnreachable) Kind() RequestOutcomeKind { return RequestOutcomeKindUnreachable }

// RequestOutcome sends one request to the daemon, trying its unix socket before its TCP port, and says how it ended: its
// typed result, a refusal it answered with an error line, or RequestUnreachable when no endpoint answered. It returns an
// error only when the request cannot be encoded or the result is not its schema.
func RequestOutcome(ctx context.Context, orchDir types.OrchDir, method string, params any, timeoutMs int64) (RequestAnswer, error) {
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
			return RequestRefused{}, nil
		default:
			return nil, fmt.Errorf("unexpected daemon line type %T", line)
		}
		if reply.Id == nil || *reply.Id != id {
			return RequestRefused{}, nil
		}
		value, err := json.Marshal(reply.Result)
		if err != nil {
			return nil, err
		}
		result, err := wire.DaemonResult(method, value, wire.Protocol())
		if err != nil {
			return nil, err
		}
		return RequestAnswered{Result: result}, nil
	}
	return RequestUnreachable{}, nil
}

// orchdAnswered is true for every answer orchd gave, a refusal included. Only an unreachable endpoint is not an answer.
func orchdAnswered(answer RequestAnswer) bool {
	return answer.Kind() != RequestOutcomeKindUnreachable
}

// UntilReached sends one attempt at a time until reached takes an outcome or deadline passes, and returns the last
// outcome. Attempts are pollMs apart: nothing that answers can wake an attempt that found no one, so it is tried again.
func UntilReached[T any](ctx context.Context, deadline time.Time, pollMs int64, send func() (T, error), reached func(T) bool) (T, error) {
	for {
		outcome, err := send()
		if err != nil {
			var zero T
			return zero, err
		}
		if reached(outcome) || !time.Now().Before(deadline) {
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
	kind   RequestOutcomeKind
	result T
}

// RequestUntilAnswered sends one request to orchd until it answers with a result accept takes, or the deadline (epoch
// milliseconds) passes. A refusal is an answer and ends the wait without a result. It returns nil when no accepted
// result came in time.
func RequestUntilAnswered[T any](ctx context.Context, orchDir types.OrchDir, method string, params any, deadline int64, timeoutMs int64, pollMs int64, accept func(T) bool) (*T, error) {
	attempt, err := UntilReached(ctx, time.UnixMilli(deadline), pollMs, func() (requestTry[T], error) {
		answer, err := RequestOutcome(ctx, orchDir, method, params, timeoutMs)
		if err != nil {
			return requestTry[T]{}, err
		}
		answered, ok := answer.(RequestAnswered)
		if !ok {
			return requestTry[T]{kind: answer.Kind()}, nil
		}
		result, err := wire.DecodeResult[T](method, answered.Result)
		if err != nil {
			return requestTry[T]{}, err
		}
		return requestTry[T]{kind: RequestOutcomeKindResult, result: result}, nil
	}, func(tried requestTry[T]) bool {
		return tried.kind == RequestOutcomeKindRefused || (tried.kind == RequestOutcomeKindResult && accept(tried.result))
	})
	if err != nil {
		return nil, err
	}
	if attempt.kind == RequestOutcomeKindResult && accept(attempt.result) {
		return &attempt.result, nil
	}
	return nil, nil
}

// RequestOnce sends one request to the daemon, trying its unix socket before its TCP port. It returns the typed result,
// or ErrNoAnswer when the daemon refused or did not reply.
func RequestOnce(ctx context.Context, orchDir types.OrchDir, method string, params any, timeoutMs int64) (json.RawMessage, error) {
	answer, err := RequestOutcome(ctx, orchDir, method, params, timeoutMs)
	if err != nil {
		return nil, err
	}
	answered, ok := answer.(RequestAnswered)
	if !ok {
		return nil, ErrNoAnswer
	}
	return answered.Result, nil
}

// JsonLineLink is a newline-framed connection that stays open until either side closes it.
type JsonLineLink interface {
	// Request writes one typed daemon request. False when the socket is gone.
	Request(ctx context.Context, id int64, method string, params any) bool
	// Close closes the connection, and calls the close handler once.
	Close()
}

// LineHandlers receives what a link carries: each server line, and the close of the connection.
type LineHandlers struct {
	OnLine  func(line wire.Line)
	OnClose func()
}

// OpenJsonLineLink opens a newline-framed connection that remains open until either side closes it. The reader of its
// lines is one goroutine per connection; each line reaches OnLine from that goroutine. It returns ErrNoAnswer when
// nothing accepted the dial.
func OpenJsonLineLink(ctx context.Context, endpoint Endpoint, handlers LineHandlers) (JsonLineLink, error) {
	conn, err := OpenConnection(ctx, endpoint)
	if err != nil {
		return nil, ErrNoAnswer
	}
	link := &jsonLineLink{conn: conn, handlers: handlers}
	go decodeScan(conn, handlers.OnLine, link.closeOnce)
	return link, nil
}

// RequestJsonLine connects once, writes the payload as one JSON line, and returns the first response line with its
// trailing newline stripped. It returns ErrNoAnswer on a connect or socket error, on the end of the stream before a full
// line, or when timeoutMs elapses.
func RequestJsonLine(ctx context.Context, endpoint Endpoint, payload any, timeoutMs int64) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return requestEncodedLine(ctx, endpoint, string(data)+"\n", timeoutMs)
}

// requestEncodedLine connects once, writes the encoded line, and returns the first response line. The connection is
// closed when the budget runs out or ctx ends.
func requestEncodedLine(ctx context.Context, endpoint Endpoint, encoded string, timeoutMs int64) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()
	conn, err := OpenConnection(ctx, endpoint)
	if err != nil {
		return "", ErrNoAnswer
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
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
func encodeRequestLine(id int64, method string, params any) (string, error) {
	var raw json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return "", err
		}
		raw = data
	}
	return wire.EncodeRequest(id, method, raw, nil), nil
}

// jsonLineLink is the connection behind a JsonLineLink. Writes from any goroutine are safe: each request is one write.
type jsonLineLink struct {
	conn     net.Conn
	handlers LineHandlers
	mu       sync.Mutex
	closed   bool
}

// Request writes one typed daemon request. It returns false when the link is closed, ctx has ended, or the write fails.
func (l *jsonLineLink) Request(ctx context.Context, id int64, method string, params any) bool {
	if ctx.Err() != nil || l.isClosed() {
		return false
	}
	encoded, err := encodeRequestLine(id, method, params)
	if err != nil {
		return false
	}
	if _, err := io.WriteString(l.conn, encoded); err != nil {
		l.closeOnce()
		return false
	}
	return true
}

// Close closes the connection.
func (l *jsonLineLink) Close() {
	l.closeOnce()
}

func (l *jsonLineLink) isClosed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closed
}

// closeOnce closes the connection and calls the close handler, the first time only.
func (l *jsonLineLink) closeOnce() {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	l.closed = true
	l.mu.Unlock()
	_ = l.conn.Close()
	if l.handlers.OnClose != nil {
		l.handlers.OnClose()
	}
}

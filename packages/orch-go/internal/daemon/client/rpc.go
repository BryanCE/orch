package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// isNotListening is whether a dial failed because nothing listens there.
func isNotListening(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED)
}

// dialTimeout is the wait for one dial, which the caller's timeout bounds.
func dialTimeout(timeoutMs int64) time.Duration {
	return time.Duration(timeoutMs) * time.Millisecond
}

// ConnectDaemon connects to the daemon: the unix socket first, then the TCP port. A daemon that
// listens nowhere is absent. One that listens and does not answer is unreachable.
func ConnectDaemon(ctx context.Context, orchDir string, timeoutMs int64) (net.Conn, error) {
	endpoints := DaemonEndpoints(types.OrchDir(orchDir))
	notListening := true
	for _, endpoint := range endpoints {
		dialCtx, cancel := context.WithTimeout(ctx, dialTimeout(timeoutMs))
		conn, err := openConnection(dialCtx, endpoint)
		cancel()
		if err == nil {
			return conn, nil
		}
		if !isNotListening(err) {
			notListening = false
		}
	}
	if notListening {
		return nil, newDaemonAbsentError(types.OrchDir(orchDir), nil)
	}
	return nil, newDaemonUnreachableError(daemonSilence{Stage: DaemonSilenceStageConnect, TimeoutMs: timeoutMs})
}

// receiveResponse reads the connection's reply lines to onLine until it stops or the daemon goes
// silent past timeoutMs. The error says why the connection ended.
func receiveResponse(conn net.Conn, timeoutMs int64, onLine func(line wire.Line) bool) error {
	var once sync.Once
	finished := make(chan error, 1)
	finish := func(err error) { once.Do(func() { finished <- err }) }
	timer := time.AfterFunc(dialTimeout(timeoutMs), func() {
		err := error(newDaemonUnreachableError(daemonSilence{Stage: DaemonSilenceStageResponse, TimeoutMs: timeoutMs}))
		finish(closeConn(conn, err))
	})
	defer timer.Stop()
	go decodeScan(conn, func(line wire.Line) {
		if onLine(line) {
			finish(nil)
		}
	}, func() { finish(errors.New("RPC connection closed")) })
	return closeConn(conn, <-finished)
}

func closeConn(conn net.Conn, cause error) error {
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return errors.Join(cause, fmt.Errorf("close daemon connection: %w", err))
	}
	return cause
}

// RpcCall sends one request to the daemon and answers its result, or the error it answered with.
func RpcCall[R any](ctx context.Context, orchDir string, call wire.Call[R], timeoutMs int64) (R, error) {
	var zero R
	conn, err := ConnectDaemon(ctx, orchDir, timeoutMs)
	if err != nil {
		return zero, err
	}
	const id int64 = 1
	if err := sendCall(conn, id, call); err != nil {
		return zero, closeConn(conn, err)
	}
	outcome, err := awaitCallOutcome(conn, id, timeoutMs)
	if err != nil {
		return zero, err
	}
	if outcome.failure != nil {
		return zero, outcome.failure
	}
	return wire.DecodeResult[R](call.Method(), outcome.result)
}

// sendCall writes the request line of one call to the connection.
func sendCall[R any](conn net.Conn, id int64, call wire.Call[R]) error {
	params, err := wire.CallParams(call)
	if err != nil {
		return err
	}
	line, err := encodeRequestLine(id, call.Method(), params)
	if err != nil {
		return err
	}
	_, err = io.WriteString(conn, line)
	return err
}

// callOutcome is the answer a call's reply carries: its result, or the error it was answered with.
type callOutcome struct {
	result  json.RawMessage
	failure error
}

// awaitCallOutcome reads the connection until the reply to request id arrives.
func awaitCallOutcome(conn net.Conn, id int64, timeoutMs int64) (callOutcome, error) {
	var outcome callOutcome
	err := receiveResponse(conn, timeoutMs, func(reply wire.Line) bool {
		answer, answered := matchCallReply(reply, id)
		if answered {
			outcome = answer
		}
		return answered
	})
	return outcome, err
}

// matchCallReply reads a reply line as the answer to request id, and says whether it is that answer.
func matchCallReply(reply wire.Line, id int64) (callOutcome, bool) {
	switch held := reply.(type) {
	case wire.ErrorLine:
		if held.Id != nil && *held.Id != id {
			return callOutcome{}, false
		}
		return callOutcome{failure: ResponseError(orchd.ServerLineError(held))}, true
	case wire.ReplyLine:
		if held.Id == nil || *held.Id != id {
			return callOutcome{}, false
		}
		return callOutcome{result: held.Result}, true
	case wire.DeliveryLine, wire.EventLine, wire.MonitorLine, wire.ScreenLine, wire.SnapshotRequiredLine:
	}
	return callOutcome{}, false
}

// SubscribeOptions are what a subscription takes beyond the daemon it follows. Place resumes
// after the last event the caller saw. Stream and Verb narrow the events. Caller says who is
// asking. ReconnectBaseMs and ReconnectCapMs bound the wait between reconnects; they come from
// settings when nil.
type SubscribeOptions struct {
	Place           *orchd.EventLogPlace
	Logger          types.Logger
	Stream          *int64
	Verb            *orchd.StreamVerb
	Caller          *orchd.Caller
	TimeoutMs       int64
	ReconnectBaseMs *int64
	ReconnectCapMs  *int64
}

// subscription is a live event subscription: the connection it holds, the retry it waits on, and
// the last event it passed on.
type subscription struct {
	mu       sync.Mutex
	closed   bool
	conn     net.Conn
	retry    *time.Timer
	lastSeq  int64
	log      string
	place    *orchd.EventLogPlace
	delay    time.Duration
	baseWait time.Duration
	capWait  time.Duration
}

// Close stops the subscription and drops its connection.
func (s *subscription) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.retry != nil {
		s.retry.Stop()
		s.retry = nil
	}
	if s.conn != nil {
		_ = s.conn.Close()
		s.conn = nil
	}
}

// LastSeq is the sequence number of the last event the subscription passed on.
func (s *subscription) LastSeq() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSeq
}

func (s *subscription) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// newSubscription makes a subscription that resumes from the options' place, waiting between reconnects as they say.
func newSubscription(options SubscribeOptions) *subscription {
	baseWait, capWait := reconnectWaits(options)
	return &subscription{place: options.Place, baseWait: baseWait, capWait: capWait, delay: baseWait}
}

// reconnectWaits is the first and the largest wait between reconnects, from the options or else the settings.
func reconnectWaits(options SubscribeOptions) (time.Duration, time.Duration) {
	defaults := settings.SettingsDefaults().Daemon
	baseMs, capMs := defaults.ReconnectBaseMs, defaults.ReconnectCapMs
	if options.ReconnectBaseMs != nil {
		baseMs = *options.ReconnectBaseMs
	}
	if options.ReconnectCapMs != nil {
		capMs = *options.ReconnectCapMs
	}
	return time.Duration(baseMs) * time.Millisecond, time.Duration(capMs) * time.Millisecond
}

// attach holds conn as the live connection and returns the place to resume from; false when closed.
func (s *subscription) attach(conn net.Conn) (*orchd.EventLogPlace, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, false
	}
	s.conn = conn
	return s.place, true
}

// detach drops conn as the live connection when it still is.
func (s *subscription) detach(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn == conn {
		s.conn = nil
	}
}

// scheduleRetry calls connect after the current wait, then doubles the wait up to the cap.
func (s *subscription) scheduleRetry(connect func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	wait := s.delay
	s.delay = min(s.delay*2, s.capWait)
	s.retry = time.AfterFunc(wait, connect)
}

// recordEvent keeps the sequence and place of an event and returns the last sequence number.
func (s *subscription) recordEvent(held wire.EventLine) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if held.Seq != nil {
		s.lastSeq = *held.Seq
		if s.log != "" {
			s.place = &orchd.EventLogPlace{Log: s.log, Seq: *held.Seq}
		}
	}
	return s.lastSeq
}

// forgetPlace drops the place, so the next subscription starts from the daemon's current state.
func (s *subscription) forgetPlace() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.place = nil
}

// adoptReply takes the log the daemon confirmed for this subscription and resets the wait.
func (s *subscription) adoptReply(held wire.ReplyLine, id int64) {
	if held.Id == nil || *held.Id != id {
		return
	}
	subscribed, err := wire.DecodeResult[orchd.SubscribeEventsResult]("subscribe-events", held.Result)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.delay = s.baseWait
	if err == nil {
		s.log = subscribed.Place.Log
	}
}

// IgnoreRefusal is the onRefused of a subscription whose refusal nothing shows.
func IgnoreRefusal(string) {}

// follower runs one subscription: it connects, sends the subscribe request, and hands each line on.
type follower struct {
	sub       *subscription
	ctx       context.Context
	orchDir   string
	options   SubscribeOptions
	onEvent   func(event types.NotifyEvent, seq int64)
	onRefused func(reason string)
	ids       int64
}

// SubscribeEvents follows the daemon's events. It reconnects with a doubling wait, resuming from the
// last event it passed on, until the caller closes it. onRefused gets the reason when the daemon
// refuses the subscription, and the subscription ends.
func SubscribeEvents(ctx context.Context, orchDir string, options SubscribeOptions, onEvent func(event types.NotifyEvent, seq int64), onRefused func(reason string)) types.EventSubscription {
	sub := newSubscription(options)
	follow := &follower{sub: sub, ctx: ctx, orchDir: orchDir, options: options, onEvent: onEvent, onRefused: onRefused}
	go follow.connect()
	return sub
}

// connect dials the daemon and subscribes on the new connection, or schedules the next try.
func (f *follower) connect() {
	if f.sub.isClosed() {
		return
	}
	conn, err := ConnectDaemon(f.ctx, f.orchDir, f.options.TimeoutMs)
	if err != nil {
		f.sub.scheduleRetry(f.connect)
		return
	}
	place, attached := f.sub.attach(conn)
	if !attached {
		f.closeLogged(conn, nil)
		return
	}
	f.ids++
	id := f.ids
	if err := f.sendSubscribe(conn, id, place); err != nil {
		f.closeLogged(conn, err)
		f.sub.scheduleRetry(f.connect)
		return
	}
	go decodeScan(conn, func(reply wire.Line) {
		if f.handle(reply, id) {
			f.closeLogged(conn, nil)
		}
	}, func() {
		f.sub.detach(conn)
		f.sub.scheduleRetry(f.connect)
	})
}

// sendSubscribe writes the subscribe-events request that resumes from place.
func (f *follower) sendSubscribe(conn net.Conn, id int64, place *orchd.EventLogPlace) error {
	params, err := json.Marshal(wire.SubscribeEventsParams{Place: place, Stream: f.options.Stream, Verb: f.options.Verb, Caller: f.options.Caller})
	if err != nil {
		return err
	}
	line, err := encodeRequestLine(id, "subscribe-events", params)
	if err != nil {
		return err
	}
	_, err = io.WriteString(conn, line)
	return err
}

// handle passes one line of the subscription on. It returns true when the subscription has ended.
func (f *follower) handle(reply wire.Line, id int64) bool {
	switch held := reply.(type) {
	case wire.EventLine:
		f.onEvent(held.Event, f.sub.recordEvent(held))
	case wire.ErrorLine:
		return f.refuse(held, id)
	case wire.SnapshotRequiredLine:
		f.sub.forgetPlace()
	case wire.ReplyLine:
		f.sub.adoptReply(held, id)
	case wire.DeliveryLine, wire.MonitorLine, wire.ScreenLine:
	}
	return false
}

// refuse ends the subscription with the reason the daemon refused it, when the refusal is for request id.
func (f *follower) refuse(held wire.ErrorLine, id int64) bool {
	if held.Id != nil && *held.Id != id {
		return false
	}
	f.sub.Close()
	f.onRefused(ResponseError(orchd.ServerLineError(held)).Error())
	return true
}

// closeLogged closes conn, logging the error that closing leaves beside the cause.
func (f *follower) closeLogged(conn net.Conn, cause error) {
	if err := closeConn(conn, cause); err != nil {
		f.logFailure(err)
	}
}

func (f *follower) logFailure(err error) {
	if f.options.Logger == nil {
		return
	}
	f.options.Logger.Info("events.subscribe-failed", log.Text("error", util.ErrorMessage(err)))
}

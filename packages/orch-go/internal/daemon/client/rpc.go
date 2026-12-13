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

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// wireLine is one decoded line the daemon sent: one of the orchd line types wire.DecodeLine returns.
type wireLine = any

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
		conn, err := OpenConnection(dialCtx, endpoint)
		cancel()
		if err == nil {
			return conn, nil
		}
		if !isNotListening(err) {
			notListening = false
		}
	}
	if notListening {
		return nil, NewDaemonAbsentError(types.OrchDir(orchDir), nil)
	}
	return nil, NewDaemonUnreachableError(DaemonSilence{Stage: DaemonSilenceStageConnect, TimeoutMs: timeoutMs})
}

// receiveResponse reads the connection's reply lines to onLine until it stops or the daemon goes
// silent past timeoutMs. The error says why the connection ended.
func receiveResponse(conn net.Conn, timeoutMs int64, onLine func(line wireLine) bool) error {
	var once sync.Once
	finished := make(chan error, 1)
	finish := func(err error) { once.Do(func() { finished <- err }) }
	timer := time.AfterFunc(dialTimeout(timeoutMs), func() {
		finish(NewDaemonUnreachableError(DaemonSilence{Stage: DaemonSilenceStageResponse, TimeoutMs: timeoutMs}))
		_ = conn.Close()
	})
	defer timer.Stop()
	go decodeScan(conn, func(line wireLine) {
		if onLine(line) {
			finish(nil)
		}
	}, func() { finish(errors.New("RPC connection closed")) })
	err := <-finished
	_ = conn.Close()
	return err
}

// RpcCall sends one request to the daemon and answers its result, or the error it answered with.
func RpcCall[R any](ctx context.Context, orchDir, method string, params any, timeoutMs int64) (R, error) {
	var zero R
	conn, err := ConnectDaemon(ctx, orchDir, timeoutMs)
	if err != nil {
		return zero, err
	}
	const id int64 = 1
	line, err := encodeRequestLine(id, method, params)
	if err != nil {
		_ = conn.Close()
		return zero, err
	}
	if _, err := io.WriteString(conn, line); err != nil {
		_ = conn.Close()
		return zero, err
	}
	var result json.RawMessage
	var failure error
	err = receiveResponse(conn, timeoutMs, func(reply wireLine) bool {
		switch held := reply.(type) {
		case orchd.ErrorLine:
			if held.Id != nil && *held.Id != id {
				return false
			}
			failure = ResponseError(held)
			return true
		case orchd.ReplyLine:
			if held.Id == nil || *held.Id != id {
				return false
			}
			encoded, marshalErr := json.Marshal(held.Result)
			if marshalErr != nil {
				failure = marshalErr
				return true
			}
			result = encoded
			return true
		}
		return false
	})
	if err != nil {
		return zero, err
	}
	if failure != nil {
		return zero, failure
	}
	decoded, err := wire.DaemonResult(method, result, wire.Protocol())
	if err != nil {
		return zero, err
	}
	var answer R
	if err := json.Unmarshal(decoded, &answer); err != nil {
		return zero, err
	}
	return answer, nil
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

// subscriptionFields are a log line's fields.
func subscriptionFields(fields map[string]any) map[string]types.LogValue {
	out := make(map[string]types.LogValue, len(fields))
	for key, value := range fields {
		encoded, err := json.Marshal(value)
		if err != nil {
			encoded = []byte(`null`)
		}
		out[key] = types.LogValue(encoded)
	}
	return out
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

// SubscribeEvents follows the daemon's events. It reconnects with a doubling wait, resuming from the
// last event it passed on, until the caller closes it. onRefused gets the reason when the daemon
// refuses the subscription, and the subscription ends.
func SubscribeEvents(ctx context.Context, orchDir string, options SubscribeOptions, onEvent func(event types.NotifyEvent, seq int64), onRefused func(reason string)) types.EventSubscription {
	defaults := settings.SettingsDefaults().Daemon
	baseMs := defaults.ReconnectBaseMs
	if options.ReconnectBaseMs != nil {
		baseMs = *options.ReconnectBaseMs
	}
	capMs := defaults.ReconnectCapMs
	if options.ReconnectCapMs != nil {
		capMs = *options.ReconnectCapMs
	}
	sub := &subscription{
		place:    options.Place,
		baseWait: time.Duration(baseMs) * time.Millisecond,
		capWait:  time.Duration(capMs) * time.Millisecond,
	}
	sub.delay = sub.baseWait
	logFailure := func(event string, err error) {
		if options.Logger == nil {
			return
		}
		options.Logger.Info(event, subscriptionFields(map[string]any{"error": util.ErrorMessage(err)}), nil)
	}
	var connect func()
	scheduleRetry := func() {
		sub.mu.Lock()
		defer sub.mu.Unlock()
		if sub.closed {
			return
		}
		wait := sub.delay
		sub.delay = min(sub.delay*2, sub.capWait)
		sub.retry = time.AfterFunc(wait, connect)
	}
	handle := func(reply wireLine, id int64) (done bool) {
		switch held := reply.(type) {
		case orchd.EventLine:
			var event types.NotifyEvent
			encoded, err := json.Marshal(held.Event)
			if err == nil {
				err = json.Unmarshal(encoded, &event)
			}
			if err != nil {
				logFailure("events.handler-failed", err)
				return false
			}
			sub.mu.Lock()
			if held.Seq != nil {
				sub.lastSeq = *held.Seq
				if sub.log != "" {
					sub.place = &orchd.EventLogPlace{Log: sub.log, Seq: *held.Seq}
				}
			}
			seq := sub.lastSeq
			sub.mu.Unlock()
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						logFailure("events.handler-failed", fmt.Errorf("%v", recovered))
					}
				}()
				onEvent(event, seq)
			}()
		case orchd.ErrorLine:
			if held.Id != nil && *held.Id != id {
				return false
			}
			sub.Close()
			if onRefused != nil {
				onRefused(ResponseError(held).Error())
			}
			return true
		case orchd.SnapshotRequiredLine:
			sub.mu.Lock()
			sub.place = nil
			sub.mu.Unlock()
		case orchd.ReplyLine:
			var subscribed orchd.SubscribeEventsResult
			encoded, err := json.Marshal(held.Result)
			if err == nil {
				err = json.Unmarshal(encoded, &subscribed)
			}
			sub.mu.Lock()
			sub.delay = sub.baseWait
			if err == nil {
				sub.log = subscribed.Place.Log
			}
			sub.mu.Unlock()
		}
		return false
	}
	var ids int64
	connect = func() {
		if sub.isClosed() {
			return
		}
		conn, err := ConnectDaemon(ctx, orchDir, options.TimeoutMs)
		if err != nil {
			scheduleRetry()
			return
		}
		sub.mu.Lock()
		if sub.closed {
			sub.mu.Unlock()
			_ = conn.Close()
			return
		}
		sub.conn = conn
		place := sub.place
		sub.mu.Unlock()
		ids++
		id := ids
		params := wire.SubscribeEventsParams{Place: place, Stream: options.Stream, Verb: options.Verb, Caller: options.Caller}
		line, err := encodeRequestLine(id, "subscribe-events", params)
		if err == nil {
			_, err = io.WriteString(conn, line)
		}
		if err != nil {
			logFailure("events.subscribe-failed", err)
			_ = conn.Close()
			scheduleRetry()
			return
		}
		go decodeScan(conn, func(reply wireLine) {
			if handle(reply, id) {
				_ = conn.Close()
			}
		}, func() {
			sub.mu.Lock()
			if sub.conn == conn {
				sub.conn = nil
			}
			sub.mu.Unlock()
			scheduleRetry()
		})
	}
	go connect()
	return sub
}

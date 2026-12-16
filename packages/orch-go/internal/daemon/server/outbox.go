package server

import (
	"context"
	"encoding/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"math"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// inFlight is the outbox rows a delivery attempt holds, by key, so a row is attempted once at a time.
// The zero value holds none.
type inFlight struct {
	mu   sync.Mutex
	keys map[string]struct{}
}

// AckOutboxRow settles an acknowledged outbox row and wakes the work loop.
func AckOutboxRow(ctx context.Context, state *DaemonState, id types.DeliveryId) (map[string]bool, error) {
	db := state.Store.Get()
	row, err := db.SelectOutboxMessage(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := db.MarkOutboxDelivered(ctx, id); err != nil {
		return nil, err
	}
	log := state.Services.Logger.ForCorrelation(types.CorrelationId(id))
	if row == nil {
		log.Debug("dispatch.acked", orchlog.Null("target"))
	} else {
		log.Info("dispatch.acked", orchlog.Text("target", row.Target))
	}
	state.Wake.Wake()
	return map[string]bool{"ok": true}, nil
}

func retryDelay(attempts float64) float64 {
	safeAttempts := 0.0
	if !math.IsNaN(attempts) && !math.IsInf(attempts, 0) {
		safeAttempts = math.Max(0, math.Floor(attempts))
	}
	return math.Min(30000, 500*math.Pow(2, math.Min(safeAttempts, 6)))
}

func retryAt(now, attempts float64) float64 {
	safeNow := 0.0
	if !math.IsNaN(now) && !math.IsInf(now, 0) {
		safeNow = math.Max(0, now)
	}
	return math.Min(js.MaxSafeInteger, safeNow+retryDelay(attempts))
}

type attemptResult string

const (
	attemptDelivered     attemptResult = "delivered"
	attemptRetried       attemptResult = "retried"
	attemptAwaiting      attemptResult = "awaiting"
	attemptUndeliverable attemptResult = "undeliverable"
	attemptInFlight      attemptResult = "in-flight"
	attemptSkipped       attemptResult = "skipped"
)

// Outbox delivers the writes queued in this orchd's store. Each write is sent until its target takes
// it, the target is gone, or its attempts run out.
type Outbox struct {
	state       *DaemonState
	send        func(target string, payload json.RawMessage, id types.DeliveryId) (types.OutboxDelivery, error)
	now         func() time.Time
	maxAttempts int64
	logger      types.Logger
}

// NewOutbox makes the outbox over this orchd's state: send carries one write to its target, now is the
// clock retry times are set by, maxAttempts is how many failed sends a write gets, and logger records
// each attempt.
func NewOutbox(state *DaemonState, send func(target string, payload json.RawMessage, id types.DeliveryId) (types.OutboxDelivery, error), now func() time.Time, maxAttempts int64, logger types.Logger) Outbox {
	return Outbox{state: state, send: send, now: now, maxAttempts: maxAttempts, logger: logger}
}

// attempt sends one queued write once and records how it went.
func (o Outbox) attempt(ctx context.Context, message types.OutboxMessage) (attemptResult, error) {
	state := o.state
	key := string(state.Directory) + "\x00" + string(message.ID)
	db := state.Store.Get()
	if result, claimed, err := claimOutboxAttempt(ctx, state, db, key, message.ID); err != nil || !claimed {
		return result, err
	}
	// Deferred before the key is released, so it runs after: the attempt has set this row's state or
	// retry time, and the loop must read that time once the key is free.
	defer wakeOutbox(state.Wake)
	defer releaseOutboxAttempt(state, key)

	log := o.logger.ForCorrelation(types.CorrelationId(message.ID))
	log.Info("dispatch.delivering", orchlog.Text("target", message.Target), orchlog.Int("attempt", message.Attempts))
	payload, err := json.Marshal(message.Payload)
	if err != nil {
		return "", err
	}
	outcome, deliverErr := o.send(message.Target, payload, message.ID)
	outcome, retryReason := classifyOutboxDelivery(outcome, deliverErr)
	result, finished, err := finishOutboxAttempt(ctx, db, log, message, outcome, o.maxAttempts)
	if err != nil || finished {
		return result, err
	}
	return o.retryOutboxAttempt(ctx, db, log, message, outcome, retryReason)
}

// claimOutboxAttempt takes the in-flight key for a row, or reports why the row is not attempted now. claimed is
// true only when the key was taken.
func claimOutboxAttempt(ctx context.Context, state *DaemonState, db *store.Store, key string, id types.DeliveryId) (attemptResult, bool, error) {
	state.outboxInFlight.mu.Lock()
	defer state.outboxInFlight.mu.Unlock()
	if _, ok := state.outboxInFlight.keys[key]; ok {
		return attemptInFlight, false, nil
	}
	open, err := db.OutboxMessageOpen(ctx, id)
	if err != nil {
		return "", false, err
	}
	if !open {
		return attemptSkipped, false, nil
	}
	if state.outboxInFlight.keys == nil {
		state.outboxInFlight.keys = make(map[string]struct{})
	}
	state.outboxInFlight.keys[key] = struct{}{}
	return "", true, nil
}

// releaseOutboxAttempt frees the in-flight key a finished attempt held.
func releaseOutboxAttempt(state *DaemonState, key string) {
	state.outboxInFlight.mu.Lock()
	delete(state.outboxInFlight.keys, key)
	state.outboxInFlight.mu.Unlock()
}

// classifyOutboxDelivery turns a send's outcome and error into the row outcome, and the reason a retry is logged with.
func classifyOutboxDelivery(outcome types.OutboxDelivery, deliverErr error) (types.OutboxDelivery, string) {
	if deliverErr == nil {
		return outcome, "error"
	}
	if control.IsAgentGone(deliverErr) {
		return types.OutboxDeliveryGone, "error"
	}
	if links.IsLinkDetached(deliverErr) {
		return types.OutboxDeliveryFailed, "bridge-detached"
	}
	return types.OutboxDeliveryFailed, "error"
}

// finishOutboxAttempt records a send that ends its row: delivered, gone, or out of attempts. finished is false
// when the row stays open for another attempt.
func finishOutboxAttempt(ctx context.Context, db *store.Store, log types.Logger, message types.OutboxMessage, outcome types.OutboxDelivery, maxAttempts int64) (attemptResult, bool, error) {
	if outcome == types.OutboxDeliveryAcked {
		return attemptDelivered, true, db.MarkOutboxDelivered(ctx, message.ID)
	}
	if outcome == types.OutboxDeliveryGone {
		if err := db.MarkOutboxUndeliverable(ctx, message.ID); err != nil {
			return "", true, err
		}
		log.Warn("dispatch.undeliverable", orchlog.Text("target", message.Target), orchlog.Int("attempts", message.Attempts+1))
		return attemptUndeliverable, true, nil
	}
	if outcome == types.OutboxDeliveryFailed && message.Attempts+1 >= maxAttempts {
		if err := db.MarkOutboxUndeliverable(ctx, message.ID); err != nil {
			return "", true, err
		}
		log.Warn("dispatch.undeliverable", orchlog.Text("target", message.Target), orchlog.Int("attempts", message.Attempts+1), orchlog.Text("reason", "attempts-exhausted"))
		return attemptUndeliverable, true, nil
	}
	return "", false, nil
}

// retryOutboxAttempt moves an open row to its next retry time, or to awaiting when its bridge acks later.
func (o Outbox) retryOutboxAttempt(ctx context.Context, db *store.Store, log types.Logger, message types.OutboxMessage, outcome types.OutboxDelivery, retryReason string) (attemptResult, error) {
	delay := retryDelay(float64(message.Attempts))
	if err := db.BumpOutboxAttempt(ctx, message.ID, retryAt(types.Millis(o.now()), float64(message.Attempts))); err != nil {
		return "", err
	}
	if outcome == types.OutboxDeliveryQueued {
		if err := db.MarkOutboxAwaiting(ctx, message.ID); err != nil {
			return "", err
		}
		log.Debug("dispatch.awaiting-ack", orchlog.Text("target", message.Target), orchlog.Int("attempt", message.Attempts), orchlog.Number("delay", delay))
		return attemptAwaiting, nil
	}
	log.Debug("retry.attempt", orchlog.Text("target", message.Target), orchlog.Int("attempt", message.Attempts+1), orchlog.Number("delay", delay), orchlog.Text("reason", retryReason))
	return attemptRetried, nil
}

// Deliver sends the one write its caller queued.
func (o Outbox) Deliver(ctx context.Context, id types.DeliveryId) error {
	db := o.state.Store.Get()
	message, err := db.SelectOutboxMessage(ctx, id)
	if err != nil || message == nil {
		return err
	}
	_, err = o.attempt(ctx, *message)
	return err
}

// Redeliver sends every open write for a target again, when its bridge attaches.
func (o Outbox) Redeliver(ctx context.Context, target string) error {
	db := o.state.Store.Get()
	messages, err := db.SelectOpenOutboxForTarget(ctx, target)
	if err != nil {
		return err
	}
	for _, message := range messages {
		if _, err := o.attempt(ctx, message); err != nil {
			return err
		}
	}
	return nil
}

// Drain sends each write that is due, resuming the pending ones left before a restart.
func (o Outbox) Drain(ctx context.Context) (map[string]int64, error) {
	db := o.state.Store.Get()
	messages, err := db.SelectPendingOutbox(ctx, types.Millis(o.now()))
	if err != nil {
		return nil, err
	}
	counts := map[string]int64{"retried": 0, "awaiting": 0}
	for _, message := range messages {
		result, err := o.attempt(ctx, message)
		if err != nil {
			return nil, err
		}
		if result == attemptRetried {
			counts["retried"]++
		} else if result == attemptAwaiting {
			counts["awaiting"]++
		}
	}
	return counts, nil
}

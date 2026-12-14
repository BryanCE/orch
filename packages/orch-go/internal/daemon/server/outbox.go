package server

import (
	"context"
	"encoding/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"math"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var outboxInFlight = struct {
	sync.Mutex
	keys map[string]struct{}
}{keys: make(map[string]struct{})}

// AckOutboxRow settles an acknowledged outbox row and wakes the work loop.
func AckOutboxRow(ctx context.Context, state *DaemonState, id string) (map[string]bool, error) {
	db := state.Store.Get()
	row, err := db.SelectOutboxMessage(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := db.MarkOutboxDelivered(ctx, id); err != nil {
		return nil, err
	}
	log := state.Services.Logger.ForCorrelation(id)
	if row == nil {
		log.Debug("dispatch.acked", orchlog.Fields(map[string]any{"target": nil}), nil)
	} else {
		log.Info("dispatch.acked", orchlog.Fields(map[string]any{"target": row.Target}), nil)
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

func attemptDelivery(ctx context.Context, state *DaemonState, message types.OutboxMessage, deps types.OutboxDeps) (attemptResult, error) {
	key := string(state.Directory) + "\x00" + message.ID
	outboxInFlight.Lock()
	if _, ok := outboxInFlight.keys[key]; ok {
		outboxInFlight.Unlock()
		return attemptInFlight, nil
	}
	db := state.Store.Get()
	open, err := db.OutboxMessageOpen(ctx, message.ID)
	if err != nil {
		outboxInFlight.Unlock()
		return "", err
	}
	if !open {
		outboxInFlight.Unlock()
		return attemptSkipped, nil
	}
	outboxInFlight.keys[key] = struct{}{}
	outboxInFlight.Unlock()
	// Deferred before the key is released, so it runs after: the attempt has set this row's state or
	// retry time, and the loop must read that time once the key is free.
	defer WakeOutbox()
	defer func() {
		outboxInFlight.Lock()
		delete(outboxInFlight.keys, key)
		outboxInFlight.Unlock()
	}()

	var log types.Logger
	if deps.Logger != nil {
		log = (*deps.Logger).ForCorrelation(message.ID)
		log.Info("dispatch.delivering", orchlog.Fields(map[string]any{"target": message.Target, "attempt": message.Attempts}), nil)
	}
	payload, err := json.Marshal(message.Payload)
	if err != nil {
		return "", err
	}
	outcome, deliverErr := deps.Deliver(message.Target, payload, message.ID)
	retryReason := "error"
	if deliverErr != nil {
		if control.IsAgentGone(deliverErr) {
			outcome = types.OutboxDeliveryGone
		} else {
			outcome = types.OutboxDeliveryFailed
			if links.IsLinkDetached(deliverErr) {
				retryReason = "bridge-detached"
			}
		}
	}
	if outcome == types.OutboxDeliveryAcked {
		return attemptDelivered, db.MarkOutboxDelivered(ctx, message.ID)
	}
	if outcome == types.OutboxDeliveryGone {
		if err := db.MarkOutboxUndeliverable(ctx, message.ID); err != nil {
			return "", err
		}
		if log != nil {
			log.Warn("dispatch.undeliverable", orchlog.Fields(map[string]any{"target": message.Target, "attempts": message.Attempts + 1}), nil)
		}
		return attemptUndeliverable, nil
	}
	if outcome == types.OutboxDeliveryFailed && message.Attempts+1 >= deps.MaxAttempts {
		if err := db.MarkOutboxUndeliverable(ctx, message.ID); err != nil {
			return "", err
		}
		if log != nil {
			log.Warn("dispatch.undeliverable", orchlog.Fields(map[string]any{"target": message.Target, "attempts": message.Attempts + 1, "reason": "attempts-exhausted"}), nil)
		}
		return attemptUndeliverable, nil
	}
	delay := retryDelay(float64(message.Attempts))
	if err := db.BumpOutboxAttempt(ctx, message.ID, retryAt(float64(deps.Now()), float64(message.Attempts))); err != nil {
		return "", err
	}
	if outcome == types.OutboxDeliveryQueued {
		if err := db.MarkOutboxAwaiting(ctx, message.ID); err != nil {
			return "", err
		}
		if log != nil {
			log.Debug("dispatch.awaiting-ack", orchlog.Fields(map[string]any{"target": message.Target, "attempt": message.Attempts, "delay": delay}), nil)
		}
		return attemptAwaiting, nil
	}
	if log != nil {
		log.Debug("retry.attempt", orchlog.Fields(map[string]any{"target": message.Target, "attempt": message.Attempts + 1, "delay": delay, "reason": retryReason}), nil)
	}
	return attemptRetried, nil
}

// DeliverOutboxMessage delivers the one write queued by its caller.
func DeliverOutboxMessage(ctx context.Context, state *DaemonState, id string, deps types.OutboxDeps) error {
	db := state.Store.Get()
	message, err := db.SelectOutboxMessage(ctx, id)
	if err != nil || message == nil {
		return err
	}
	_, err = attemptDelivery(ctx, state, *message, deps)
	return err
}

// RedeliverOpenRows re-delivers every open row for a target when its bridge attaches.
func RedeliverOpenRows(ctx context.Context, state *DaemonState, target string, deps types.OutboxDeps) error {
	db := state.Store.Get()
	messages, err := db.SelectOpenOutboxForTarget(ctx, target)
	if err != nil {
		return err
	}
	for _, message := range messages {
		if _, err := attemptDelivery(ctx, state, message, deps); err != nil {
			return err
		}
	}
	return nil
}

// DrainOutbox drains due messages, resuming pending rows left before a restart.
func DrainOutbox(ctx context.Context, state *DaemonState, deps types.OutboxDeps) (map[string]int64, error) {
	db := state.Store.Get()
	messages, err := db.SelectPendingOutbox(ctx, float64(deps.Now()))
	if err != nil {
		return nil, err
	}
	counts := map[string]int64{"retried": 0, "awaiting": 0}
	for _, message := range messages {
		result, err := attemptDelivery(ctx, state, message, deps)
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

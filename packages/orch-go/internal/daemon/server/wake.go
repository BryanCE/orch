package server

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

func waitForSignal(ctx context.Context, signal <-chan struct{}, timeout time.Duration) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-signal:
		return nil
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WakeSignal broadcasts a wake to every goroutine parked on Next.
type WakeSignal struct {
	mu      sync.Mutex
	pending chan struct{}
	wakes   atomic.Uint64
	// outbox holds the outbox loop's wait on outboxKey. Changed by WakeOutbox.
	outbox Waiters
}

// CreateWakeSignal constructs a broadcast wake signal.
func CreateWakeSignal() *WakeSignal {
	return &WakeSignal{pending: make(chan struct{})}
}

// Wake releases every goroutine waiting on the current signal.
func (w *WakeSignal) Wake() {
	w.mu.Lock()
	close(w.pending)
	w.pending = make(chan struct{})
	w.mu.Unlock()
}

// Next waits for the next wake, cancellation, or timeout.
func (w *WakeSignal) Next(ctx context.Context, timeout time.Duration) error {
	w.mu.Lock()
	pending := w.pending
	w.mu.Unlock()
	return waitForSignal(ctx, pending, timeout)
}

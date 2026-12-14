package server

import (
	"context"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// The waiters orchd's requests hold open. Each is keyed as its comment says.
var (
	// QuestionWaiters is keyed by agent id. Changed when a question of the agent is asked, answered or dropped.
	QuestionWaiters = createWaiters()
	// StatusWaiters is keyed by agent id. Changed when the agent's status row is written or its bridge attaches or detaches.
	StatusWaiters = createWaiters()
	// AgentWaiters is keyed by agent id. Changed when the agent's row is created.
	AgentWaiters = createWaiters()
	// LockWaiters is keyed by lock pattern. Changed when a command lock on the pattern is released.
	LockWaiters = createWaiters()
	// OutboxWaiters is keyed by outboxKey. Changed by WakeOutbox.
	OutboxWaiters = createWaiters()
)

// outboxKey is the key the outbox loop waits on.
const outboxKey = "outbox"

// NoDeadline is the wait that has no deadline: it ends only when its settled function holds or its context ends.
const NoDeadline = time.Duration(math.MaxInt64)

// outboxWakes counts the calls to WakeOutbox. The loop reads it before a drain and waits for a larger count after.
var outboxWakes atomic.Uint64

// WakeOutbox wakes the outbox loop. It is called where a write enters the outbox, where a delivery
// attempt ends and sets its row's retry time, and where an agent's status or link changes.
func WakeOutbox() {
	outboxWakes.Add(1)
	OutboxWaiters.Changed(outboxKey)
}

// OutboxQueued is called after a row is inserted into the outbox. The insert is a queued write,
// so it is landed first, and then the loop is woken to read it.
func OutboxQueued(ctx context.Context, db *store.Store) {
	db.DrainWrites(ctx)
	WakeOutbox()
}

// OutboxWakeCount returns how many times WakeOutbox has been called.
func OutboxWakeCount() uint64 {
	return outboxWakes.Load()
}

// OutboxWaitSince waits until WakeOutbox has been called past seen, or until wait passes. It returns
// true when the outbox was woken and false when wait passed first, and ctx's error when ctx ends first.
func OutboxWaitSince(ctx context.Context, seen uint64, wait time.Duration) (bool, error) {
	return OutboxWaiters.SettledWithin(ctx, []string{outboxKey}, wait, func() (bool, error) {
		return OutboxWakeCount() != seen, nil
	})
}

// AgentStatusChanged resumes the requests waiting on an agent after its status row is written or its
// link attaches or detaches, and wakes the outbox, which may now deliver to that agent.
func AgentStatusChanged(key string) {
	StatusWaiters.Changed(key)
	WakeOutbox()
}

// Waiters holds requests open until something changes, by key.
type Waiters struct {
	mu      sync.Mutex
	waiting map[string]map[chan struct{}]struct{}
}

// createWaiters constructs a set of waiters with none held.
func createWaiters() *Waiters {
	return &Waiters{waiting: make(map[string]map[chan struct{}]struct{})}
}

// Changed resumes every waiter on key.
func (w *Waiters) Changed(key string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for signal := range w.waiting[key] {
		select {
		case signal <- struct{}{}:
		default:
		}
	}
}

// SettledWithin waits until settled holds. settled is read at once, then after each change of any
// of keys. It returns true when settled holds and false when wait passes first, and it returns
// ctx's error when ctx ends first.
func (w *Waiters) SettledWithin(ctx context.Context, keys []string, wait time.Duration, settled func() (bool, error)) (bool, error) {
	deadline := time.Now().Add(wait)
	held, err := settled()
	if err != nil || held {
		return held, err
	}
	for {
		// The waiter registers before settled is read again, so a change made after the first read is seen.
		signal, release := w.register(keys)
		held, err := settled()
		if err != nil || held {
			release()
			return held, err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			release()
			return false, nil
		}
		err = waitForSignal(ctx, signal, remaining)
		release()
		if err != nil {
			return false, err
		}
	}
}

// register holds a waiter on keys. The channel it returns receives once when any of keys changes, and
// the function it returns removes every hold the waiter has.
func (w *Waiters) register(keys []string) (<-chan struct{}, func()) {
	signal := make(chan struct{}, 1)
	w.mu.Lock()
	for _, key := range keys {
		if w.waiting[key] == nil {
			w.waiting[key] = make(map[chan struct{}]struct{})
		}
		w.waiting[key][signal] = struct{}{}
	}
	w.mu.Unlock()
	return signal, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		for _, key := range keys {
			delete(w.waiting[key], signal)
			if len(w.waiting[key]) == 0 {
				delete(w.waiting, key)
			}
		}
	}
}

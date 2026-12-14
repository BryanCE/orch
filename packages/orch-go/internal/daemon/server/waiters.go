package server

import (
	"context"
	"sync"
	"time"
)

// The waiters orchd's requests hold open. Each is keyed as its comment says.
var (
	// QuestionWaiters is keyed by agent id. Changed when a question of the agent is asked, answered or dropped.
	QuestionWaiters = CreateWaiters()
	// StatusWaiters is keyed by agent id. Changed when the agent's status row is written or its bridge attaches or detaches.
	StatusWaiters = CreateWaiters()
	// AgentWaiters is keyed by agent id. Changed when the agent's row is created.
	AgentWaiters = CreateWaiters()
	// LockWaiters is keyed by lock pattern. Changed when a command lock on the pattern is released.
	LockWaiters = CreateWaiters()
)

// Waiters holds requests open until something changes, by key.
type Waiters struct {
	mu      sync.Mutex
	waiting map[string]map[chan struct{}]struct{}
}

// CreateWaiters constructs a set of waiters with none held.
func CreateWaiters() *Waiters {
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
	held, err := settled()
	if err != nil || held {
		return held, err
	}
	deadline := time.Now().Add(wait)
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

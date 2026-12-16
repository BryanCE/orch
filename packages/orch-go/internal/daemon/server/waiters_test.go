package server_test

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
)

// yieldLimit bounds how many times a test yields while it waits for a waiter to register.
const yieldLimit = 1_000_000

// awaitRegistered yields until n waiters hold key, and fails the test when they never do.
func awaitRegistered(t *testing.T, w *server.Waiters, key string, n int) {
	t.Helper()
	for range yieldLimit {
		if w.HeldBy(key) == n {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d waiters never held %q", n, key)
}

// assertNoHolds fails the test when any waiter still holds a key.
func assertNoHolds(t *testing.T, w *server.Waiters) {
	t.Helper()
	if keys := w.KeyCount(); keys != 0 {
		t.Fatalf("%d keys still hold waiters after the wait ended", keys)
	}
}

func TestWaitersChangedResumesEveryWaiterOnKey(t *testing.T) {
	w := server.CreateWaiters()
	ctx := context.Background()
	const count = 20
	var readyA, readyB atomic.Bool
	results := make(chan string, count+1)
	for range count {
		go func() {
			held, err := w.SettledWithin(ctx, []string{"agent-a"}, time.Hour, time.Now, func() (bool, error) { return readyA.Load(), nil })
			if err != nil || !held {
				t.Errorf("wait on agent-a: held %v, err %v", held, err)
			}
			results <- "agent-a"
		}()
	}
	go func() {
		held, err := w.SettledWithin(ctx, []string{"agent-b"}, time.Hour, time.Now, func() (bool, error) { return readyB.Load(), nil })
		if err != nil || !held {
			t.Errorf("wait on agent-b: held %v, err %v", held, err)
		}
		results <- "agent-b"
	}()
	awaitRegistered(t, w, "agent-a", count)
	awaitRegistered(t, w, "agent-b", 1)
	readyA.Store(true)
	w.Changed("agent-a")
	for range count {
		if got := <-results; got != "agent-a" {
			t.Fatalf("change of agent-a released %q", got)
		}
	}
	select {
	case got := <-results:
		t.Fatalf("waiter on another key released: %s", got)
	case <-time.After(20 * time.Millisecond):
	}
	readyB.Store(true)
	w.Changed("agent-b")
	if got := <-results; got != "agent-b" {
		t.Fatalf("change of agent-b released %q", got)
	}
	assertNoHolds(t, w)
}

func TestWaitersSettledWithinOverSeveralKeysResumesOnEither(t *testing.T) {
	w := server.CreateWaiters()
	keys := []string{"agent-a", "agent-b"}
	for _, key := range keys {
		var ready atomic.Bool
		done := make(chan bool, 1)
		go func() {
			held, err := w.SettledWithin(context.Background(), keys, time.Hour, time.Now, func() (bool, error) { return ready.Load(), nil })
			if err != nil {
				t.Errorf("SettledWithin over %v: %v", keys, err)
			}
			done <- held
		}()
		awaitRegistered(t, w, "agent-a", 1)
		awaitRegistered(t, w, "agent-b", 1)
		ready.Store(true)
		w.Changed(key)
		if !<-done {
			t.Fatalf("SettledWithin over %v did not hold after a change of %q", keys, key)
		}
		assertNoHolds(t, w)
	}
}

func TestWaitersSettledWithinResumesAtDeadline(t *testing.T) {
	w := server.CreateWaiters()
	never := func() (bool, error) { return false, nil }
	held, err := w.SettledWithin(context.Background(), []string{"agent-a"}, 10*time.Millisecond, time.Now, never)
	if err != nil || held {
		t.Fatalf("SettledWithin at its deadline: held %v, err %v", held, err)
	}
	held, err = w.SettledWithin(context.Background(), nil, 10*time.Millisecond, time.Now, never)
	if err != nil || held {
		t.Fatalf("SettledWithin with no keys at its deadline: held %v, err %v", held, err)
	}
	assertNoHolds(t, w)
}

func TestWaitersSettledWithinReturnsWhenContextEnds(t *testing.T) {
	w := server.CreateWaiters()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	held, err := w.SettledWithin(ctx, []string{"agent-a"}, time.Hour, time.Now, func() (bool, error) { return false, nil })
	if !errors.Is(err, context.Canceled) || held {
		t.Fatalf("SettledWithin after its context ended: held %v, err %v", held, err)
	}
	assertNoHolds(t, w)
}

func TestWaitersZeroWaitReturnsAtOnce(t *testing.T) {
	w := server.CreateWaiters()
	held, err := w.SettledWithin(context.Background(), []string{"agent-a", "agent-b"}, 0, time.Now, func() (bool, error) { return false, nil })
	if err != nil || held {
		t.Fatalf("SettledWithin with a zero wait: held %v, err %v", held, err)
	}
	assertNoHolds(t, w)
}

func TestWaitersSettledAtOnceNeverWaits(t *testing.T) {
	w := server.CreateWaiters()
	held, err := w.SettledWithin(context.Background(), []string{"agent-a"}, time.Hour, time.Now, func() (bool, error) { return true, nil })
	if err != nil || !held {
		t.Fatalf("SettledWithin on a settled state: held %v, err %v", held, err)
	}
	assertNoHolds(t, w)
}

func TestWaitersSettledWithinKeepsChangeBetweenReads(t *testing.T) {
	w := server.CreateWaiters()
	ready := false
	reads := 0
	settled := func() (bool, error) {
		reads++
		if reads == 1 {
			// The change lands after the first read and before the waiter registers.
			ready = true
			w.Changed("agent-a")
			return false, nil
		}
		return ready, nil
	}
	held, err := w.SettledWithin(context.Background(), []string{"agent-a"}, time.Hour, time.Now, settled)
	if err != nil || !held {
		t.Fatalf("SettledWithin lost a change between its reads: held %v, err %v", held, err)
	}
	assertNoHolds(t, w)
}

func TestWaitersSettledWithinWakesOnChange(t *testing.T) {
	w := server.CreateWaiters()
	var ready atomic.Bool
	go func() {
		ready.Store(true)
		w.Changed("agent-a")
	}()
	held, err := w.SettledWithin(context.Background(), []string{"agent-a"}, time.Minute, time.Now, func() (bool, error) { return ready.Load(), nil })
	if err != nil || !held {
		t.Fatalf("SettledWithin after a change: held %v, err %v", held, err)
	}
	assertNoHolds(t, w)
}

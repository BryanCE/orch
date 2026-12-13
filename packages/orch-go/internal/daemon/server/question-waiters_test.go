package server

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestQuestionWaitersBroadcastIsScopedToAgent(t *testing.T) {
	waiters := NewQuestionWaiters()
	const count = 20
	results := make(chan string, count+1)
	var ready sync.WaitGroup
	ready.Add(count + 1)
	for range count {
		go func() {
			ready.Done()
			if err := waiters.NextQuestionChange(context.Background(), "agent-a", time.Second); err != nil {
				t.Errorf("wait: %v", err)
			}
			results <- "agent-a"
		}()
	}
	go func() {
		ready.Done()
		_ = waiters.NextQuestionChange(context.Background(), "agent-b", time.Second)
		results <- "agent-b"
	}()
	ready.Wait()
	time.Sleep(10 * time.Millisecond)
	waiters.QuestionsChanged("agent-a")
	for range count {
		if got := <-results; got != "agent-a" {
			t.Fatalf("wake released %q", got)
		}
	}
	select {
	case got := <-results:
		t.Fatalf("unrelated waiter released: %s", got)
	case <-time.After(20 * time.Millisecond):
	}
}

package server

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestWakeSignalBroadcastReleasesExactlyCurrentWaiters(t *testing.T) {
	wake := CreateWakeSignal()
	const count = 24
	results := make(chan int, count+1)
	var ready sync.WaitGroup
	ready.Add(count)
	for i := range count {
		go func(id int) {
			ready.Done()
			_ = wake.Next(context.Background(), time.Second)
			results <- id
		}(i)
	}
	ready.Wait()
	time.Sleep(10 * time.Millisecond)
	wake.Wake()
	seen := make(map[int]bool)
	for range count {
		id := <-results
		if seen[id] {
			t.Fatalf("waiter %d released twice", id)
		}
		seen[id] = true
	}
	wake.Wake()
	select {
	case <-results:
		t.Fatal("wake released a waiter that was not parked")
	case <-time.After(20 * time.Millisecond):
	}
}

package server

import (
	"context"
	"errors"
	"testing"
)

func TestWakeBeforeWaitIsNotLost(t *testing.T) {
	seen := OutboxWakeCount()
	WakeOutbox()
	woken, err := OutboxWaitSince(context.Background(), seen, NoDeadline)
	if err != nil || !woken {
		t.Fatalf("wait after a wake = (%v, %v), want (true, nil)", woken, err)
	}
}

func TestWakeDuringWaitResumesIt(t *testing.T) {
	seen := OutboxWakeCount()
	go WakeOutbox()
	woken, err := OutboxWaitSince(context.Background(), seen, NoDeadline)
	if err != nil || !woken {
		t.Fatalf("wait resumed by a wake = (%v, %v), want (true, nil)", woken, err)
	}
}

func TestWaitWithNoWakeEndsAtItsDeadline(t *testing.T) {
	woken, err := OutboxWaitSince(context.Background(), OutboxWakeCount(), 0)
	if err != nil || woken {
		t.Fatalf("wait with no wake = (%v, %v), want (false, nil)", woken, err)
	}
}

func TestCancelledContextEndsWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := OutboxWaitSince(ctx, OutboxWakeCount(), NoDeadline)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("wait on a cancelled context err = %v, want context.Canceled", err)
	}
}

func TestAgentStatusChangedWakesOutbox(t *testing.T) {
	seen := OutboxWakeCount()
	AgentStatusChanged("agent:status-wake")
	if OutboxWakeCount() == seen {
		t.Fatal("AgentStatusChanged did not wake the outbox")
	}
}

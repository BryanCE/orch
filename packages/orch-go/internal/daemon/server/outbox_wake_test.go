package server

import (
	"context"
	"errors"
	"testing"
)

func TestWakeBeforeWaitIsNotLost(t *testing.T) {
	wake := CreateWakeSignal()
	seen := OutboxWakeCount(wake)
	WakeOutbox(wake)
	woken, err := OutboxWaitSince(context.Background(), wake, seen, NoDeadline)
	if err != nil || !woken {
		t.Fatalf("wait after a wake = (%v, %v), want (true, nil)", woken, err)
	}
}

func TestWakeDuringWaitResumesIt(t *testing.T) {
	wake := CreateWakeSignal()
	seen := OutboxWakeCount(wake)
	go WakeOutbox(wake)
	woken, err := OutboxWaitSince(context.Background(), wake, seen, NoDeadline)
	if err != nil || !woken {
		t.Fatalf("wait resumed by a wake = (%v, %v), want (true, nil)", woken, err)
	}
}

func TestWaitWithNoWakeEndsAtItsDeadline(t *testing.T) {
	wake := CreateWakeSignal()
	woken, err := OutboxWaitSince(context.Background(), wake, OutboxWakeCount(wake), 0)
	if err != nil || woken {
		t.Fatalf("wait with no wake = (%v, %v), want (false, nil)", woken, err)
	}
}

func TestCancelledContextEndsWait(t *testing.T) {
	wake := CreateWakeSignal()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := OutboxWaitSince(ctx, wake, OutboxWakeCount(wake), NoDeadline)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("wait on a cancelled context err = %v, want context.Canceled", err)
	}
}

func TestAgentStatusChangedWakesOutbox(t *testing.T) {
	state := &DaemonState{Wake: CreateWakeSignal()}
	seen := OutboxWakeCount(state.Wake)
	AgentStatusChanged(state, "agent:status-wake")
	if OutboxWakeCount(state.Wake) == seen {
		t.Fatal("AgentStatusChanged did not wake the outbox")
	}
}

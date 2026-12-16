package server_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"
	"time"
)

func TestWakeBeforeWaitIsNotLost(t *testing.T) {
	wake := server.CreateWakeSignal()
	seen := server.OutboxWakeCount(wake)
	server.WakeOutbox(wake)
	woken, err := server.OutboxWaitSince(context.Background(), wake, seen, server.NoDeadline, time.Now)
	if err != nil || !woken {
		t.Fatalf("wait after a wake = (%v, %v), want (true, nil)", woken, err)
	}
}

func TestWakeDuringWaitResumesIt(t *testing.T) {
	wake := server.CreateWakeSignal()
	seen := server.OutboxWakeCount(wake)
	go server.WakeOutbox(wake)
	woken, err := server.OutboxWaitSince(context.Background(), wake, seen, server.NoDeadline, time.Now)
	if err != nil || !woken {
		t.Fatalf("wait resumed by a wake = (%v, %v), want (true, nil)", woken, err)
	}
}

func TestWaitWithNoWakeEndsAtItsDeadline(t *testing.T) {
	wake := server.CreateWakeSignal()
	woken, err := server.OutboxWaitSince(context.Background(), wake, server.OutboxWakeCount(wake), 0, time.Now)
	if err != nil || woken {
		t.Fatalf("wait with no wake = (%v, %v), want (false, nil)", woken, err)
	}
}

func TestCancelledContextEndsWait(t *testing.T) {
	wake := server.CreateWakeSignal()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := server.OutboxWaitSince(ctx, wake, server.OutboxWakeCount(wake), server.NoDeadline, time.Now)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("wait on a cancelled context err = %v, want context.Canceled", err)
	}
}

func TestAgentStatusChangedWakesOutbox(t *testing.T) {
	state := &server.DaemonState{Wake: server.CreateWakeSignal()}
	seen := server.OutboxWakeCount(state.Wake)
	server.AgentStatusChanged(state, "agent:status-wake")
	if server.OutboxWakeCount(state.Wake) == seen {
		t.Fatal("AgentStatusChanged did not wake the outbox")
	}
}

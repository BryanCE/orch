package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestWaitersParity(t *testing.T) {
	ctx := context.Background()
	keys := []string{"agent"}
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/waiters.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settledAtOnce":
				held, err := server.CreateWaiters().SettledWithin(ctx, keys, 0, func() (bool, error) { return true, nil })
				if err != nil {
					t.Fatalf("SettledWithin: %v", err)
				}
				parity.Same(t, call, held)
			case "notSettledInTime":
				held, err := server.CreateWaiters().SettledWithin(ctx, keys, 0, func() (bool, error) { return false, nil })
				if err != nil {
					t.Fatalf("SettledWithin: %v", err)
				}
				parity.Same(t, call, held)
			case "settledAfterChange":
				waiters := server.CreateWaiters()
				var ready atomic.Bool
				go func() {
					ready.Store(true)
					waiters.Changed("agent")
				}()
				held, err := waiters.SettledWithin(ctx, keys, time.Second, func() (bool, error) { return ready.Load(), nil })
				if err != nil {
					t.Fatalf("SettledWithin: %v", err)
				}
				parity.Same(t, call, held)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

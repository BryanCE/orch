package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestWakeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/wake.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "CreateWakeSignal":
				parity.Same(t, call, CreateWakeSignal())
			case "Next":
				timeout := parity.Arg[time.Duration](t, call, 0)
				signal := CreateWakeSignal()
				if err := signal.Next(context.Background(), timeout); err != nil {
					t.Fatalf("Next: %v", err)
				}
				// A settled TypeScript Promise is recorded as an empty JSON object.
				parity.Same(t, call, struct{}{})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

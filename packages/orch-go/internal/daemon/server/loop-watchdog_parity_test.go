package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLoopWatchdogParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/loop-watchdog.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "StartLoopWatchdog":
				stallMs := parity.Arg[int64](t, call, 0)
				intervalMs := parity.Arg[int64](t, call, 1)
				watchdog := StartLoopWatchdog(nil, stallMs, intervalMs)
				watchdog.Stop()
				parity.Same(t, call, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

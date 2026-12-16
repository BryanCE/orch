package notify_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMonitorParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/monitor.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "inWatcherScope":
				event := parity.Arg[notify.View](t, call, 0)
				scope := parity.Arg[types.ResolvedCallerScope](t, call, 1)
				callerSpace := parity.Arg[orchd.Optional[string]](t, call, 2)
				parity.Same(t, call, notify.InWatcherScope(event, scope, callerSpace))
			case "onMonitor":
				on := parity.Arg[[]orchd.AgentState](t, call, 0)
				event := parity.Arg[notify.View](t, call, 1)
				parity.Same(t, call, notify.OnMonitor(on)(event))
			case "renderEventLine":
				event := parity.Arg[notify.View](t, call, 0)
				coordinate := parity.Arg[string](t, call, 1)
				summaryChars := parity.Arg[int](t, call, 2)
				parity.Same(t, call, notify.RenderEventLine(event, coordinate, summaryChars))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

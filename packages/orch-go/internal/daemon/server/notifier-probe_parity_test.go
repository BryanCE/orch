package server

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestProbeNotifiersParity(t *testing.T) {
	herdrBackend := herdr.NewHerdrBackend(herdr.CreateHerdrCli(context.Background(), run.Runner(nil), nil), func(string) string { return "" }, nil)
	sinks.RegisterNotifier(herdrBackend.Notifier())
	calls := parity.Calls(t, "scripts/parity/daemon/server/notifier-probe.ts")
	notifiers := sinks.CreateBuiltinNotifiers(
		func(string) string { return "" },
		func(string) bool { return false },
		run.Runner(nil),
		func() bool { return false },
		func(context.Context) bool { return false },
		func(context.Context, string, string, string, time.Duration) (bool, error) { return false, nil },
	)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "probeNotifiers":
				choices, err := ProbeNotifiers(context.Background(), nil, notifiers)
				parity.SameResult(t, call, choices, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

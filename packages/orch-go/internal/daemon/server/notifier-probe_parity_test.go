package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProbeNotifiersParity(t *testing.T) {
	herdrBackend := herdr.NewHerdrBackendOnCli(herdr.CreateHerdrCli(context.Background(), run.Runner(nil), time.Now, func(types.ToolExecRecord) {}), func(string) string { return "" })
	calls := parity.Calls(t, "scripts/parity/daemon/server/notifier-probe.ts")
	notifiers := sinks.NewNotifiers(herdrBackend.Notifier()).CreateBuiltinNotifiers(
		func(string) string { return "" },
		func(string) bool { return false },
		run.Runner(nil),
		func() bool { return false },
		func(context.Context) (bool, error) { return false, nil },
		func(context.Context, string, string, string, time.Duration) (bool, error) { return false, nil },
	)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "probeNotifiers":
				choices, err := server.ProbeNotifiers(context.Background(), nil, notifiers)
				parity.SameResult(t, call, choices, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

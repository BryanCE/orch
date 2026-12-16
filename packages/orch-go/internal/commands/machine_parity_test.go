package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTimeoutMsParity(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	services := types.DaemonClient{Settings: settings.InMemorySettingsManager(reg, orchd.Optional[string]{}, "settings.json")}
	for _, call := range parity.Calls(t, "scripts/parity/commands/machine.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			if call.Fn != "timeoutMs" {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			key := parity.Arg[string](t, call, 1)
			timeouts := services.Settings.Effective().Timeouts
			byKey := map[string]int64{"machine_ms": commands.MachineMs(services), "adapter_command_ms": commands.AdapterCommandMs(services), "wait_ms": timeouts.WaitMs, "reset_ready_ms": timeouts.ResetReadyMs}
			parity.Same(t, call, byKey[key])
		})
	}
}

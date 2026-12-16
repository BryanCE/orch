package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRepairParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/repair.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "repairChoicesFor":
				defect := parity.Arg[types.SettingsDefect](t, call, 0)
				parity.Same(t, call, settings.RepairChoicesFor(defect))
			case "createRepairState":
				defects := parity.Arg[[]types.SettingsDefect](t, call, 0)
				parity.Same(t, call, settings.CreateRepairState(defects))
			case "automaticRepairState":
				defects := parity.Arg[[]types.SettingsDefect](t, call, 0)
				parity.Same(t, call, settings.AutomaticRepairState(defects))
			case "repairReducer":
				state := parity.Arg[types.RepairState](t, call, 0)
				action := parity.Arg[types.RepairAction](t, call, 1)
				got, err := settings.RepairReducer(state, action)
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, got)
			case "plannedRepairs":
				state := parity.Arg[types.RepairState](t, call, 0)
				got, err := settings.PlannedRepairs(state)
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

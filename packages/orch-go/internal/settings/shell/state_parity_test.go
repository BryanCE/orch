package shell_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellStateParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/state.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "AsBrowsing":
				state := parity.Arg[types.EditorState](t, call, 0)
				parity.Same(t, call, shell.XAsBrowsing(state))
			case "StepFocus":
				state := parity.Arg[types.BrowsingState](t, call, 0)
				filter := parity.Arg[string](t, call, 1)
				direction := parity.Arg[types.MoveDirection](t, call, 2)
				parity.Same(t, call, shell.XStepFocus(state, filter, direction))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

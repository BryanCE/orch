package index_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSetupRequiredMessageParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/setup.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "setupRequiredMessage":
				orchDir := types.OrchDir(parity.Arg[string](t, call, 0))
				parity.Same(t, call, index.SetupRequiredMessage(orchDir))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

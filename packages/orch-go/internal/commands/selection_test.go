package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSelectionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/selection.ts") {
		switch call.Fn {
		case "agentFlags":
			parity.Same(t, call, AgentFlags(cli.ParsedFlags{Store: parity.Arg[map[string]any](t, call, 0)}))
		case "adapterIdOrDie":
			adapter, err := AdapterIdOrDie(parity.Arg[string](t, call, 0))
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, adapter)
			}
		case "pickAdapter":
			flags := parity.Arg[types.AgentFlags](t, call, 0)
			settings := parity.Arg[types.OrchSettings](t, call, 1)
			adapter, err := PickAdapter(flags, settings)
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, adapter)
			}
		case "agentAdapter":
			flags := parity.Arg[types.AgentFlags](t, call, 0)
			settings := parity.Arg[types.OrchSettings](t, call, 1)
			recorded := parity.Arg[*string](t, call, 2)
			adapter, err := AgentAdapter(flags, settings, recorded)
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, adapter)
			}
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

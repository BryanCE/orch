package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// defaultAdapterSettings is the settings the parity script builds: only defaults.adapter matters.
func defaultAdapterSettings(adapter *string) types.OrchSettings {
	var settings types.OrchSettings
	if adapter != nil {
		id := types.AdapterId(*adapter)
		settings.Defaults.Adapter = &id
	}
	return settings
}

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
			// An undefined default adapter is left out of the recorded arguments.
			var defaultAdapter *string
			if len(call.Args) > 1 {
				defaultAdapter = parity.Arg[*string](t, call, 1)
			}
			settings := defaultAdapterSettings(defaultAdapter)
			adapter, err := PickAdapter(flags, settings)
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, adapter)
			}
		case "agentAdapter":
			flags := parity.Arg[types.AgentFlags](t, call, 0)
			settings := defaultAdapterSettings(parity.Arg[*string](t, call, 1))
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

package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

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
		settings.Defaults.Adapter = orchd.Some(id)
	}
	return settings
}

func TestSelectionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/selection.ts") {
		switch call.Fn {
		case "agentFlags":
			parity.Same(t, call, commands.AgentFlags(parity.Arg[cli.ParsedFlags](t, call, 0)))
		case "adapterIdOrDie":
			adapter, err := commands.AdapterIdOrDie(parity.Arg[string](t, call, 0))
			if err != nil {
				parity.SameError(t, call, err)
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
			adapter, err := commands.PickAdapter(flags, settings)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, adapter)
			}
		case "agentAdapter":
			flags := parity.Arg[types.AgentFlags](t, call, 0)
			settings := defaultAdapterSettings(parity.Arg[*string](t, call, 1))
			recorded := parity.Arg[orchd.Optional[string]](t, call, 2)
			adapter, err := commands.AgentAdapter(flags, settings, recorded)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, adapter)
			}
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

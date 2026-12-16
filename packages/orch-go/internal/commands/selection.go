package commands

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AgentFlags returns the harness, plexer, model, and thinking named by parsed flags.
func AgentFlags(flags cli.ParsedFlags) types.AgentFlags {
	return types.AgentFlags{
		AdapterFlag:  orchd.Maybe(flags.Value("--harness")),
		BackendFlag:  orchd.Maybe(flags.Value("--plexer")),
		ModelFlag:    orchd.Maybe(flags.Value("--model")),
		ThinkingFlag: orchd.Maybe(flags.Value("--thinking")),
	}
}

// AdapterIdOrDie returns a harness id, refused with the supported ones when it names none.
func AdapterIdOrDie(id string) (types.AdapterId, error) {
	adapter := types.AdapterId(id)
	if shared.IsAdapterId(id) {
		return adapter, nil
	}
	supported := make([]string, len(orchd.AdapterIdValues))
	for i, candidate := range orchd.AdapterIdValues {
		supported[i] = string(candidate)
	}
	return "", refusal.NewSpawnRefusalError(fmt.Sprintf("Unknown adapter %q. Supported adapters: %s.", id, strings.Join(supported, ", ")))
}

// PickAdapter selects and validates the harness for a command.
func PickAdapter(flags types.AgentFlags, settings types.OrchSettings) (types.AdapterId, error) {
	selected := ""
	if flags.AdapterFlag.Set {
		selected = flags.AdapterFlag.Value
	} else if settings.Defaults.Adapter.Set {
		selected = string(settings.Defaults.Adapter.Value)
	}
	if selected == "" {
		return "", refusal.Die("no harness selected - pass --harness <harness> or run `orch setup` to pick one")
	}
	return AdapterIdOrDie(selected)
}

// AgentAdapter returns the recorded harness for a running agent, refusing a different selection.
func AgentAdapter(flags types.AgentFlags, settings types.OrchSettings, recorded orchd.Optional[string]) (types.AdapterId, error) {
	if recorded.Value == "" {
		return PickAdapter(flags, settings)
	}
	adapter, err := AdapterIdOrDie(recorded.Value)
	if err != nil {
		return "", err
	}
	if flags.AdapterFlag.Set && flags.AdapterFlag.Value != string(adapter) {
		return "", refusal.Die(fmt.Sprintf("this agent runs %s; --harness %s cannot change it", adapter, flags.AdapterFlag.Value))
	}
	return adapter, nil
}

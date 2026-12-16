package control_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type dispatchParityInput struct {
	Has        []string            `json:"has"`
	Single     map[string]string   `json:"single"`
	Many       map[string][]string `json:"many"`
	Positional []string            `json:"positional"`
}

func TestControlParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/control.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "pipedText":
				source := parity.Arg[string](t, call, 0)
				instruction := parity.Arg[string](t, call, 1)
				result := parity.Arg[string](t, call, 2)
				parity.Same(t, call, control.PipedText(source, instruction, result))
			case "dispatchFlags":
				input := parity.Arg[dispatchParityInput](t, call, 0)
				flags := cli.ParsedFlags{Switches: map[string]bool{}, Singles: input.Single, Lists: input.Many}
				for _, name := range input.Has {
					flags.Switches[name] = true
				}
				invocation := cli.Invocation{
					Flags:      flags,
					Positional: input.Positional,
				}
				got := control.DispatchFlags(invocation)
				result := map[string]any{
					"raw":         got.Raw,
					"json":        got.JSON,
					"withPaths":   got.WithPaths,
					"keepContext": got.KeepContext,
					"positional":  got.Positional,
				}
				if got.AdapterFlag.Set {
					result["adapterFlag"] = got.AdapterFlag.Value
				}
				if got.BackendFlag.Set {
					result["backendFlag"] = got.BackendFlag.Value
				}
				if got.ModelFlag.Set {
					result["modelFlag"] = got.ModelFlag.Value
				}
				if got.ThinkingFlag.Set {
					result["thinkingFlag"] = got.ThinkingFlag.Value
				}
				if got.PromptFile.Set {
					result["promptFile"] = got.PromptFile.Value
				}
				if got.Rename.Set {
					result["rename"] = got.Rename.Value
				}
				parity.Same(t, call, result)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

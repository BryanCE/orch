package control

import (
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
				parity.Same(t, call, PipedText(source, instruction, result))
			case "dispatchFlags":
				input := parity.Arg[dispatchParityInput](t, call, 0)
				store := make(map[string]any)
				for _, name := range input.Has {
					store[name] = true
				}
				for name, value := range input.Single {
					store[name] = value
				}
				for name, values := range input.Many {
					store[name] = values
				}
				invocation := cli.Invocation{
					Flags:      cli.ParsedFlags{Store: store},
					Positional: input.Positional,
				}
				got := DispatchFlags(invocation)
				result := map[string]any{
					"raw":         got.Raw,
					"json":        got.JSON,
					"withPaths":   got.WithPaths,
					"keepContext": got.KeepContext,
					"positional":  got.Positional,
				}
				if got.AdapterFlag != nil {
					result["adapterFlag"] = *got.AdapterFlag
				}
				if got.BackendFlag != nil {
					result["backendFlag"] = *got.BackendFlag
				}
				if got.ModelFlag != nil {
					result["modelFlag"] = *got.ModelFlag
				}
				if got.ThinkingFlag != nil {
					result["thinkingFlag"] = *got.ThinkingFlag
				}
				if got.PromptFile != nil {
					result["promptFile"] = *got.PromptFile
				}
				if got.Rename != nil {
					result["rename"] = *got.Rename
				}
				parity.Same(t, call, result)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

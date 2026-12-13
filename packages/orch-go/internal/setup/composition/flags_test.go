package composition

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestFlagsParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/setup/flags.ts") {
		switch c.Fn {
		case "ValidateSetupFlag":
			kind := parity.Arg[string](t, c, 0)
			value := parity.Arg[string](t, c, 1)
			supported := parity.Arg[[]string](t, c, 2)
			got, err := ValidateSetupFlag(kind, value, supported)
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "ParseSetupOptions":
			values := parity.Arg[[]string](t, c, 0)
			store := make(map[string]any)
			for index := 0; index < len(values); index++ {
				name := values[index]
				if name == "--model" || name == "--runtime" || name == "--harness" || name == "--plexer" {
					if index+1 < len(values) {
						value := values[index+1]
						if name == "--model" {
							existing, ok := store[name].([]string)
							if !ok {
								existing = []string{}
							}
							store[name] = append(existing, value)
						} else {
							store[name] = value
						}
						index++
					}
				} else {
					store[name] = true
				}
			}
			parity.Same(t, c, ParseSetupOptions(cli.ParsedFlags{Store: store}, false))
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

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
				parity.SameError(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "ParseSetupOptions":
			values := parity.Arg[[]string](t, c, 0)
			flags := cli.ParsedFlags{Switches: map[string]bool{}, Singles: map[string]string{}, Lists: map[string][]string{}}
			for index := 0; index < len(values); index++ {
				name := values[index]
				if name == "--model" || name == "--runtime" || name == "--harness" || name == "--plexer" {
					if index+1 < len(values) {
						value := values[index+1]
						if name == "--model" {
							flags.Lists[name] = append(flags.Lists[name], value)
						} else {
							flags.Singles[name] = value
						}
						index++
					}
				} else {
					flags.Switches[name] = true
				}
			}
			parity.Same(t, c, ParseSetupOptions(flags, false))
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

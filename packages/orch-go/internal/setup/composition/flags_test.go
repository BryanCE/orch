package composition_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
)

func TestFlagsParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/setup/flags.ts") {
		switch c.Fn {
		case "ValidateSetupFlag":
			kind := parity.Arg[string](t, c, 0)
			value := parity.Arg[string](t, c, 1)
			supported := parity.Arg[[]string](t, c, 2)
			got, err := composition.ValidateSetupFlag(kind, value, supported)
			if err != nil {
				parity.SameError(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "ParseSetupOptions":
			values := parity.Arg[[]string](t, c, 0)
			parity.Same(t, c, composition.ParseSetupOptions(setupFlagsOf(values), false))
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

// setupFlagsOf reads a recorded argv into parsed flags: --model is a list, the other valued flags are singles, and every other word is a switch.
func setupFlagsOf(values []string) cli.ParsedFlags {
	flags := cli.ParsedFlags{Switches: map[string]bool{}, Singles: map[string]string{}, Lists: map[string][]string{}}
	for index := 0; index < len(values); index++ {
		name := values[index]
		if !setupValuedFlag(name) {
			flags.Switches[name] = true
			continue
		}
		if index+1 >= len(values) {
			continue
		}
		value := values[index+1]
		if name == "--model" {
			flags.Lists[name] = append(flags.Lists[name], value)
		} else {
			flags.Singles[name] = value
		}
		index++
	}
	return flags
}

// setupValuedFlag reports whether the flag takes the word after it as its value.
func setupValuedFlag(name string) bool {
	switch name {
	case "--model", "--runtime", "--harness", "--plexer":
		return true
	}
	return false
}

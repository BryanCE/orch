package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestParseLogOptionsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/logs.ts") {
		options, err := parseLogOptions(parity.Arg[[]string](t, call, 0), parity.Arg[float64](t, call, 1))
		parity.SameResult(t, call, options, err)
	}
}

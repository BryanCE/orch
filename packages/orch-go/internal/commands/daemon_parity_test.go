package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type governanceFlagInput struct {
	Present      []string          `json:"present"`
	SingleValues map[string]string `json:"singleValues"`
}

func TestGovernanceFlagsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/daemon.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			if call.Fn != "governanceFlags" {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			input := parity.Arg[governanceFlagInput](t, call, 0)
			store := make(map[string]any, len(input.Present)+len(input.SingleValues))
			for _, name := range input.Present {
				store[name] = true
			}
			for name, value := range input.SingleValues {
				store[name] = value
			}
			parity.Same(t, call, GovernanceFlags(cli.ParsedFlags{Store: store}))
		})
	}
}

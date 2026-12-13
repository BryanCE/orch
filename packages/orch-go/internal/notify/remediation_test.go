package notify

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRemediationParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/remediation.ts") {
		config := map[string]any{}
		if len(call.Args) > 1 {
			config = parity.Arg[map[string]any](t, call, 1)
		}
		var declared *string
		if len(call.Args) > 2 {
			value := parity.Arg[string](t, call, 2)
			declared = &value
		}
		got := NotifierRemediation(parity.Arg[string](t, call, 0), config, declared)
		parity.Same(t, call, got)
	}
}

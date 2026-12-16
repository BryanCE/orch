package sinks_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRemediationParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/remediation.ts") {
		var config struct {
			Command []string `json:"command"`
		}
		if len(call.Args) > 1 {
			config = parity.Arg[struct {
				Command []string `json:"command"`
			}](t, call, 1)
		}
		var declared *string
		if len(call.Args) > 2 {
			value := parity.Arg[string](t, call, 2)
			declared = &value
		}
		got := sinks.NotifierRemediation(parity.Arg[string](t, call, 0), config.Command, declared)
		parity.Same(t, call, got)
	}
}

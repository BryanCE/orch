package sinks_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestRouterParity checks NotifierRegistry.Validate against the registry in router.ts.
func TestRouterParity(t *testing.T) {
	registry := sinks.CreateNotifierRegistry("", types.GlobalSettings{}, nil, sinks.NotifierRegistryOptions{
		Warn:   func(string) {},
		Getenv: func(string) string { return "" },
		Exists: func(string) bool { return false },
	})
	for _, call := range parity.Calls(t, "scripts/parity/notify/router.ts") {
		switch call.Fn {
		case "validate":
			problems := registry.Validate(parity.Arg[types.NotifyEntry](t, call, 0))
			if problems == nil {
				problems = []string{}
			}
			parity.Same(t, call, problems)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

package headless_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLogPathOfParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/headless/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "logPathOf":
				directory := parity.Arg[string](t, call, 0)
				key := parity.Arg[string](t, call, 1)
				parity.Same(t, call, headless.LogPathOf(directory, key))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

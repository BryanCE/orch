package tui

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDimParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/tui/screen.ts") {
		if call.Fn != "dim" {
			t.Fatalf("unknown function %q", call.Fn)
		}
		parity.Same(t, call, Dim(parity.Arg[string](t, call, 0)))
	}
}

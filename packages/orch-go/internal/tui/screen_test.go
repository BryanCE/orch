package tui_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func TestDimParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/tui/screen.ts") {
		if call.Fn != "dim" {
			t.Fatalf("unknown function %q", call.Fn)
		}
		parity.Same(t, call, tui.Dim(parity.Arg[string](t, call, 0)))
	}
}

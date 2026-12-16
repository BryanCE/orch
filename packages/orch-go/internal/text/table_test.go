package text_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
)

func TestRenderTableParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/table.ts") {
		if call.Fn != "renderTable" {
			t.Errorf("unknown parity function %q", call.Fn)
			continue
		}
		parity.Same(t, call, text.RenderTable(parity.Arg[[]string](t, call, 0), parity.Arg[[][]string](t, call, 1), parity.Arg[[]int](t, call, 2)))
	}
}

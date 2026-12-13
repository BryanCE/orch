package session

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRenderViewEntryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/render-view-entry.ts") {
		entry := parity.Arg[orchd.SessionViewEntry](t, call, 0)
		if call.Fn != "renderViewEntry" {
			t.Fatalf("unknown function %q", call.Fn)
		}
		parity.Same(t, call, RenderViewEntry(entry))
	}
}

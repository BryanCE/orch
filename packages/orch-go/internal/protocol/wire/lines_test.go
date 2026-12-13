package wire

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLinesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/lines.ts") {
		if call.Fn != "isStreamMethod" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, IsStreamMethod(parity.Arg[string](t, call, 0)))
	}
}

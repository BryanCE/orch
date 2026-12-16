package wire_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLinesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/lines.ts") {
		if call.Fn != "isStreamMethod" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, wire.IsStreamMethod(parity.Arg[string](t, call, 0)))
	}
}

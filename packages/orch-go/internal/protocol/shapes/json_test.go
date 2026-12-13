package shapes

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestJsonParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/shapes/json.ts") {
		if call.Fn != "IsJsonValue" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, IsJsonValue(parity.Arg[any](t, call, 0)))
	}
}

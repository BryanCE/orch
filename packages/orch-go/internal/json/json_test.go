package json

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestJSONParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/json.ts") {
		parity.Same(t, call, IsRecord(parity.Arg[any](t, call, 0)))
	}
}

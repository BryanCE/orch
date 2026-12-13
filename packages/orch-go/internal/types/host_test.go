package types

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestHostParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/host.ts") {
		parity.Same(t, c, IsHostId(parity.Arg[any](t, c, 0)))
	}
}

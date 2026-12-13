package doctor

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCheckStoreParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/doctor/store.ts") {
		if c.Fn != "CheckStore" {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		parity.Same(t, c, CheckStore(parity.Arg[string](t, c, 0)))
	}
}

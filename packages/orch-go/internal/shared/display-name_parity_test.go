package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDisplayNameParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/display-name.ts") {
		switch call.Fn {
		case "displayName":
			name := orchd.OfPointer(parity.Arg[*string](t, call, 0))
			key := parity.Arg[string](t, call, 1)
			parity.Same(t, call, DisplayName(name, key))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

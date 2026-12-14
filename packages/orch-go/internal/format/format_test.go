package format

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestFormatParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/format.ts") {
		switch call.Fn {
		case "formatTimestamp":
			precision := "second"
			if len(call.Args) > 1 {
				precision = parity.Arg[string](t, call, 1)
			}
			parity.Same(t, call, FormatTimestamp(parity.Arg[float64](t, call, 0), precision))
		case "formatHostOffline":
			parity.Same(t, call, FormatHostOffline(parity.Arg[string](t, call, 0), parity.Arg[*float64](t, call, 1)))
		case "formatAge":
			parity.Same(t, call, FormatAge(parity.Arg[any](t, call, 0)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

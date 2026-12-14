package text

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTextParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/text.ts") {
		switch call.Fn {
		case "textValue":
			parity.Same(t, call, TextValue(parity.Arg[any](t, call, 0)))
		case "truncate":
			parity.Same(t, call, Truncate(parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1)))
		case "truncateOptional":
			parity.Same(t, call, TruncateOptional(parity.Arg[any](t, call, 0), parity.Arg[int](t, call, 1)))
		case "firstNonEmptyText":
			values := make([]*string, len(call.Args))
			for i := range call.Args {
				values[i] = parity.Arg[*string](t, call, i)
			}
			parity.Same(t, call, FirstNonEmptyText(values...))
		case "isNameUnderAny":
			parity.Same(t, call, IsNameUnderAny(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[string](t, call, 2)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

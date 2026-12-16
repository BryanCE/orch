package text_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
)

func TestTextParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/text.ts") {
		switch call.Fn {
		case "textValue":
			parity.Same(t, call, text.TextValue(parity.Arg[orchd.JsonValue](t, call, 0)))
		case "truncate":
			parity.Same(t, call, text.Truncate(parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1)))
		case "truncateOptional":
			parity.Same(t, call, text.TruncateOptional(parity.Arg[orchd.JsonValue](t, call, 0), parity.Arg[int](t, call, 1)))
		case "firstNonEmptyText":
			values := make([]orchd.Optional[string], len(call.Args))
			for i := range call.Args {
				values[i] = parity.Arg[orchd.Optional[string]](t, call, i)
			}
			parity.Same(t, call, text.FirstNonEmptyText(values...))
		case "nonEmpty":
			parity.Same(t, call, orchd.NonEmpty(parity.Arg[string](t, call, 0)))
		case "isNameUnderAny":
			parity.Same(t, call, text.IsNameUnderAny(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[string](t, call, 2)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

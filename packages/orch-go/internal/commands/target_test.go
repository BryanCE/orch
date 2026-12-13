package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTargetParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/target.ts") {
		switch call.Fn {
		case "firstNonEmptyText":
			values := make([]*string, len(call.Args))
			for i := range call.Args {
				var value *string
				if stringValue := parity.Arg[*string](t, call, i); stringValue != nil {
					value = stringValue
				}
				values[i] = value
			}
			parity.Same(t, call, FirstNonEmptyText(values...))
		case "resultText":
			parity.Same(t, call, ResultText(parity.Arg[any](t, call, 0)))
		case "die":
			parity.Same(t, call, Die(parity.Arg[string](t, call, 0)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

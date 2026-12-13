package notify

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSinkPureFunctions(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/sinks.ts") {
		switch call.Fn {
		case "stringArray":
			parity.Same(t, call, StringArray(parity.Arg[any](t, call, 0)))
		case "commandArgv":
			parity.Same(t, call, CommandArgv(parity.Arg[any](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

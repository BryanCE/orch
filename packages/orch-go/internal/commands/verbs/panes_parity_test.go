package verbs

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRequiredWordParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/panes.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "requiredWord":
				invocation := parity.Arg[cli.Invocation](t, call, 0)
				index := parity.Arg[int](t, call, 1)
				word, err := RequiredWord(invocation, index)
				if err != nil {
					parity.Same(t, call, err)
					return
				}
				parity.Same(t, call, word)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

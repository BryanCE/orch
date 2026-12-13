package council

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRoundFileParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/round-file.ts") {
		switch call.Fn {
		case "roundFileName":
			parity.Same(t, call, RoundFileName(parity.Arg[int](t, call, 0)))
		case "roundFileLayout":
			parity.Same(t, call, RoundFileLayout(parity.Arg[int](t, call, 0)))
		case "parseRoundFile":
			parity.Same(t, call, ParseRoundFile(parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

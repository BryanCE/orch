package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPlexerParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/plexer.ts") {
		switch call.Fn {
		case "describeHandle":
			parity.Same(t, call, DescribeHandle(parity.Arg[string](t, call, 0)))
		case "isBackendId":
			parity.Same(t, call, IsBackendId(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

package cli_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDetachKeyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/cli/detach-key.ts") {
		switch call.Fn {
		case "detachByte":
			value, err := cli.DetachByte(parity.Arg[string](t, call, 0))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, value)
			}
		case "splitAtDetach":
			chunk := parity.Arg[[]int](t, call, 0)
			bytes := make([]byte, len(chunk))
			for index, value := range chunk {
				bytes[index] = byte(value)
			}
			forward, detached := cli.SplitAtDetach(bytes, byte(parity.Arg[int](t, call, 1)))
			values := make([]int, len(forward))
			for index, value := range forward {
				values[index] = int(value)
			}
			parity.Same(t, call, map[string]any{"forward": values, "detached": detached})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

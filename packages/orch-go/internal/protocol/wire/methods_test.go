package wire

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestMethodsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/methods.ts") {
		switch call.Fn {
		case "daemonResult":
			method := parity.Arg[string](t, call, 0)
			value := parity.Arg[json.RawMessage](t, call, 1)
			got, err := DaemonResult(method, value, Protocol())
			if err != nil {
				parity.SameError(t, call, err)
				continue
			}
			parity.Same(t, call, got)
		case "isRpcMethod":
			parity.Same(t, call, isRPCMethodName(parity.ArgText(t, call, 0)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

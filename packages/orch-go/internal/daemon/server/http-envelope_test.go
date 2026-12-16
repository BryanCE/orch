package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCallAnswerParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/http-envelope.ts") {
		switch call.Fn {
		case "callAnswer":
			response := parity.Arg[callResponse](t, call, 0)
			answer, err := CallAnswer(response)
			if err != nil {
				parity.SameError(t, call, err)
				continue
			}
			parity.Same(t, call, answer)
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

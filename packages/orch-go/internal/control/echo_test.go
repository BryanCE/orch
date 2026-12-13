package control

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEchoParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/control/echo.ts") {
		switch call.Fn {
		case "expectEcho":
			ExpectEcho(parity.Arg[string](t, call, 0), parity.Arg[TypedPrompt](t, call, 1))
			parity.Same(t, call, nil)
		case "takeEcho":
			parity.Same(t, call, TakeEcho(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1)))
		case "echoAwaited":
			parity.Same(t, call, EchoAwaited(parity.Arg[string](t, call, 0)))
		case "heldPrompts":
			parity.Same(t, call, HeldPrompts(parity.Arg[string](t, call, 0)))
		case "forgetEchoes":
			ForgetEchoes(parity.Arg[string](t, call, 0))
			parity.Same(t, call, nil)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

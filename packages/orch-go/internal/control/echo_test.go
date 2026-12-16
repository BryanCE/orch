package control_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEchoParity(t *testing.T) {
	prompts := control.NewPrompts()
	for _, call := range parity.Calls(t, "scripts/parity/control/echo.ts") {
		switch call.Fn {
		case "expectEcho":
			prompts.ExpectEcho(parity.Arg[string](t, call, 0), parity.Arg[control.TypedPrompt](t, call, 1))
			parity.Same(t, call, json.RawMessage("null"))
		case "takeEcho":
			parity.Same(t, call, prompts.TakeEcho(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1)))
		case "echoAwaited":
			parity.Same(t, call, prompts.EchoAwaited(parity.Arg[types.DeliveryId](t, call, 0)))
		case "heldPrompts":
			parity.Same(t, call, prompts.HeldPrompts(parity.Arg[string](t, call, 0)))
		case "forgetEchoes":
			prompts.ForgetEchoes(parity.Arg[string](t, call, 0))
			parity.Same(t, call, json.RawMessage("null"))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

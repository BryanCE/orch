package refusal

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestGuardRefusalParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/grants/refusal.ts") {
		switch call.Fn {
		case "guardRefusalCodes":
			parity.Same(t, call, GuardRefusalCodes)
		case "guardRefusal":
			code := parity.Arg[string](t, call, 0)
			message := parity.Arg[string](t, call, 1)
			parity.Same(t, call, GuardRefusal{Code: GuardRefusalCode(code), Message: message})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

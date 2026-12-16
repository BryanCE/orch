package grants_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestGuardRefusalParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/grants/refusal.ts") {
		switch call.Fn {
		case "guardRefusalCodes":
			parity.Same(t, call, orchd.GuardRefusalCodeValues)
		case "guardRefusal":
			code := parity.Arg[string](t, call, 0)
			message := parity.Arg[string](t, call, 1)
			// The TypeScript result is the Error object: only its own enumerable field, code, is recorded.
			refusal := grants.GuardRefusal{Code: grants.GuardRefusalCode(code), Message: message}
			if refusal.Error() != message {
				t.Errorf("guardRefusal(%q): message %q, want %q", code, refusal.Error(), message)
			}
			parity.Same(t, call, map[string]string{"code": string(refusal.Code)})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

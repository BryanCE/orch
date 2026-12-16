package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestNotTheHumanParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/grant.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "notTheHuman":
				id := parity.Arg[string](t, call, 0)
				parity.SameError(t, call, handlers.NotTheHuman(id))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

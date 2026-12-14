package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHomeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/home.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "homeLabel":
				name := parity.Arg[string](t, call, 0)
				parity.Same(t, call, HomeLabel(name))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

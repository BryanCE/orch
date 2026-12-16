package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSelfParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/self.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "registeredId":
				self := parity.Arg[orchd.SelfResult](t, call, 0)
				id, err := commands.RegisteredId(self)
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				parity.Same(t, call, id)
			case "refuseNonOperatorOverride":
				self := parity.Arg[orchd.SelfResult](t, call, 0)
				flag := parity.Arg[string](t, call, 1)
				parity.SameError(t, call, commands.RefuseNonOperatorOverride(self, flag))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

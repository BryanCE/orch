package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestResolveParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/resolve.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "targetName":
				resolved := parity.Arg[commands.ResolvedTarget](t, call, 0)
				parity.Same(t, call, commands.TargetName(resolved))
			case "placeLabel":
				resolved := parity.Arg[commands.ResolvedLifecycle](t, call, 0)
				parity.Same(t, call, commands.PlaceLabel(resolved))
			case "refuseForeignHolder":
				self := parity.Arg[commands.CallerSelf](t, call, 0)
				target := parity.Arg[string](t, call, 1)
				resolved := parity.Arg[struct {
					Holder     orchd.Optional[string] `json:"holder"`
					CallerOwns bool                   `json:"callerOwns"`
				}](t, call, 2)
				override := false
				if len(call.Args) > 3 {
					override = parity.Arg[bool](t, call, 3)
				}
				parity.SameError(t, call, commands.RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, override))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

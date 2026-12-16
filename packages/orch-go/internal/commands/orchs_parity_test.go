package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestOrchsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/orchs.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "matchOrchs":
				orchs := parity.Arg[[]orchd.PeerOrch](t, call, 0)
				target := parity.Arg[string](t, call, 1)
				parity.Same(t, call, commands.MatchOrchs(orchs, target))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

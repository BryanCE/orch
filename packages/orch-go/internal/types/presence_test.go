package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestPresenceParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/presence.ts") {
		switch c.Fn {
		case "notDead":
			var entry *orchd.PresenceEntry
			if string(c.Args[0]) != "null" {
				entry = parity.Arg[*orchd.PresenceEntry](t, c, 0)
			}
			parity.Same(t, c, types.NotDead(entry))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

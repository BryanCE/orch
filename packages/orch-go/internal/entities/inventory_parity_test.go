package entities_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestInventoryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/entities/inventory.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "sortEntities":
				rows := parity.Arg[[]orchd.Entity](t, call, 0)
				parity.Same(t, call, entities.SortEntities(rows))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

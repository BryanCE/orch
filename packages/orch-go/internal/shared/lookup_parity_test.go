package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLookupParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/lookup.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "viewForKey":
				views := parity.Arg[map[string]orchd.AgentView](t, call, 0)
				key := parity.Arg[string](t, call, 1)
				parity.Same(t, call, shared.ViewForKey(views, key))
			case "addressOf":
				view := parity.Arg[orchd.AgentView](t, call, 0)
				presenceByID := parity.Arg[map[string]orchd.PresenceEntry](t, call, 1)
				parity.Same(t, call, shared.AddressOf(view, presenceByID))
			case "indexPresenceById":
				presence := parity.Arg[[]orchd.PresenceEntry](t, call, 0)
				parity.Same(t, call, shared.IndexPresenceByID(presence))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

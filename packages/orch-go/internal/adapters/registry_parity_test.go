package adapters

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestRegistryParity checks the adapter registry against registry.ts.
func TestRegistryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/adapters/registry.ts") {
		switch call.Fn {
		case "allAdapters":
			ids := []string{}
			for _, adapter := range AllAdapters("", nil, nil) {
				ids = append(ids, string(adapter.Id))
			}
			parity.Same(t, call, ids)
		case "getAdapter":
			adapter, found := GetAdapter(parity.Arg[types.AdapterId](t, call, 0), "", nil, nil)
			if !found {
				parity.Same(t, call, nil)
				continue
			}
			parity.Same(t, call, string(adapter.Id))
		case "resolveAdapter":
			adapter, err := ResolveAdapter(types.AdapterId(parity.Arg[string](t, call, 0)), "", nil, nil)
			parity.SameResult(t, call, string(adapter.Id), err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

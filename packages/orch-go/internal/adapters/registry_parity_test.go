package adapters_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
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
			for _, adapter := range adapters.AllAdapters("", nil) {
				ids = append(ids, string(adapter.Id))
			}
			parity.Same(t, call, ids)
		case "getAdapter":
			adapter, found := adapters.GetAdapter(parity.Arg[types.AdapterId](t, call, 0), "", nil)
			if !found {
				parity.Same(t, call, json.RawMessage("null"))
				continue
			}
			parity.Same(t, call, string(adapter.Id))
		case "resolveAdapter":
			adapter, err := adapters.ResolveAdapter(types.AdapterId(parity.Arg[string](t, call, 0)), "", nil)
			parity.SameResult(t, call, string(adapter.Id), err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

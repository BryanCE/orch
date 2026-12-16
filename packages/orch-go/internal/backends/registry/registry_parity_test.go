package registry_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// optionsArg is the options object a recorded resolveBackend call carries.
type optionsArg struct {
	Explicit   string                 `json:"explicit"`
	Configured orchd.Optional[string] `json:"configured"`
}

// TestRegistryParity checks the backend registry against registry.ts, with the default backends registered.
func TestRegistryParity(t *testing.T) {
	ctx := context.Background()
	r := registry.NewRegistry(ctx, func(string) string { return "" }, time.Now, func() float64 { return 0.5 }, nil, nil, func() {}, func(types.ToolExecRecord) {}, logtest.Discard{})
	for _, call := range parity.Calls(t, "scripts/parity/backends/registry.ts") {
		switch call.Fn {
		case "allBackends":
			ids := []string{}
			for _, backend := range r.AllBackends() {
				ids = append(ids, string(backend.ID()))
			}
			parity.Same(t, call, ids)
		case "getBackend":
			backend, found := r.GetBackend(types.BackendId(parity.Arg[string](t, call, 0)))
			if !found {
				parity.Same(t, call, json.RawMessage("null"))
				continue
			}
			parity.Same(t, call, string(backend.ID()))
		case "resolveBackend":
			opts := parity.Arg[optionsArg](t, call, 0)
			backend, err := r.ResolveBackend(ctx, registry.ResolveBackendOptions{Explicit: opts.Explicit, Configured: opts.Configured})
			if err != nil {
				parity.SameError(t, call, err)
				continue
			}
			parity.Same(t, call, string(backend.ID()))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

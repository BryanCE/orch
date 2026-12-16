package entities_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCensusParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/entities/census.ts")
	settings := types.OrchSettings{}
	views := map[string]orchd.AgentView{}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "enabledBackends":
				ids := []string{}
				for _, backend := range entities.NewCensus(registry.NewRegistryOf()).EnabledBackends(settings) {
					ids = append(ids, string(backend.ID()))
				}
				parity.Same(t, call, ids)
			case "heldCensus":
				got, err := entities.NewCensus(registry.NewRegistryOf()).HeldCensus(context.Background(), nil, settings, views)
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

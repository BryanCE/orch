package registry_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestActivePaneHudParity(t *testing.T) {
	r := registry.RegistryWith([]registry.PaneHudProvider{inactiveProvider(t)})
	for _, call := range parity.Calls(t, "scripts/parity/backends/hud.ts") {
		switch call.Fn {
		case "activePaneHud":
			hud := r.ActivePaneHud(context.Background(), nil, nil)
			task := "fixture"
			hud.StatusReporter(orchd.Optional[string]{})(types.PaneStatusSnapshot{State: "working", Task: task})
			labels := <-hud.ReadLabels(func(orchd.PaneLabels) { t.Fatal("the inert hud read labels") })
			parity.Same(t, call, struct {
				Labels bool `json:"labels"`
			}{Labels: labels})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

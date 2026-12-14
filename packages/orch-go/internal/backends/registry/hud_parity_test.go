package registry

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestActivePaneHudParity(t *testing.T) {
	withProviders(t, []paneHudProvider{{
		isActive: func(context.Context, *store.Store, *string) bool { return false },
		hud: func(context.Context, *store.Store, *string) types.PaneHud {
			t.Fatal("an inactive provider was asked for its hud")
			return nil
		},
	}})
	for _, call := range parity.Calls(t, "scripts/parity/backends/hud.ts") {
		switch call.Fn {
		case "activePaneHud":
			hud := ActivePaneHud(context.Background(), nil, nil)
			task := "fixture"
			hud.StatusReporter(nil)(types.PaneStatusSnapshot{State: "working", Task: &task})
			labels := <-hud.ReadLabels(func(orchd.PaneLabels) { t.Fatal("the inert hud read labels") })
			parity.Same(t, call, struct {
				Labels bool `json:"labels"`
			}{Labels: labels})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

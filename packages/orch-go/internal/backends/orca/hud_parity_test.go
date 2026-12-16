package orca_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOrcaHudParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/orca/hud.ts") {
		switch call.Fn {
		case "inactiveWithoutId", "inactiveWithoutPane":
			id := parity.Arg[*string](t, call, 0)
			paneID := parity.Arg[orchd.Optional[string]](t, call, 1)
			state := parity.Arg[string](t, call, 2)
			asked := []string{}
			hud := orca.CreateOrcaHud(func(context.Context, types.PlacedHandle) (orchd.Optional[int64], error) {
				asked = append(asked, "shell")
				return orchd.Some(int64(42)), nil
			}, func(int) orchd.Optional[string] {
				asked = append(asked, "tty")
				return orchd.Some("/dev/pts/7")
			}, func(tty, frame string) error {
				asked = append(asked, "write:"+tty+":"+frame)
				return nil
			})
			hud.CreatePaneStatusReporter(context.Background(), nil, id, paneID)(types.PaneStatusSnapshot{State: state})
			parity.Same(t, call, struct {
				HudActive bool     `json:"hudActive"`
				Asked     []string `json:"asked"`
			}{HudActive: hud.HudActive(context.Background(), nil, id), Asked: asked})
		case "readLabels":
			result := <-orca.CreateOrcaHud(nil, nil, nil).ReadLabels(context.Background(), func(orchd.PaneLabels) {})
			parity.Same(t, call, result)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

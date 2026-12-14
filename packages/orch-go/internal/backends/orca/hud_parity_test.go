package orca

import (
	"context"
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
			paneID := parity.Arg[*string](t, call, 1)
			state := parity.Arg[string](t, call, 2)
			asked := []string{}
			hud := createOrcaHud(orcaHudDeps{
				ShellPIDOf: func(context.Context, string) (*int64, error) {
					asked = append(asked, "shell")
					pid := int64(42)
					return &pid, nil
				},
				TTYOf: func(int) *string {
					asked = append(asked, "tty")
					tty := "/dev/pts/7"
					return &tty
				},
				WriteTTY: func(tty, frame string) error {
					asked = append(asked, "write:"+tty+":"+frame)
					return nil
				},
			})
			hud.CreatePaneStatusReporter(context.Background(), nil, id, paneID)(types.PaneStatusSnapshot{State: state})
			parity.Same(t, call, struct {
				HudActive bool     `json:"hudActive"`
				Asked     []string `json:"asked"`
			}{HudActive: hud.HudActive(context.Background(), nil, id), Asked: asked})
		case "readLabels":
			result := <-createOrcaHud(orcaHudDeps{}).ReadLabels(context.Background(), func(orchd.PaneLabels) {})
			parity.Same(t, call, result)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestProjectSettingsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/project-settings.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "agentProjectDirectory":
				agentID := parity.Arg[string](t, call, 0)
				got, err := server.AgentProjectDirectory(ctx, state, agentID)
				parity.SameResult(t, call, got, err)
			case "agentProjectSettings":
				agentID := parity.Arg[string](t, call, 0)
				got, err := server.AgentProjectSettings(ctx, state, agentID)
				parity.SameResult(t, call, got, err)
			case "agentSettings":
				agentID := parity.Arg[string](t, call, 0)
				got, err := server.AgentSettings(ctx, state, agentID)
				parity.SameResult(t, call, got, err)
			case "globalSettings":
				got, err := state.Services.GlobalSettings()
				parity.SameResult(t, call, got, err)
			case "lockRulingSettings":
				agent := orchd.OfPointer(parity.Arg[*string](t, call, 0))
				cwd := parity.Arg[string](t, call, 1)
				got, err := server.LockRulingSettings(ctx, state, agent, cwd)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

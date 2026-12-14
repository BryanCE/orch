package handlers

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCleanParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/clean.ts", dir)
	for _, call := range calls {
		switch call.Fn {
		case "liveWorktreeOwner":
			got := LiveWorktreeOwner(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1))
			parity.Same(t, call, got)
		case "cleanStore":
			params := parity.Arg[orchd.CleanBody](t, call, 3)
			handle := storetest.Handle(t, dir)
			opened := handle.Get()
			defaults := settings.SettingsDefaults().Worktrees
			worktreeConfig := types.WorktreeConfig{
				Provider:          types.WorktreeProviderId(defaults.Provider),
				BranchPrefix:      defaults.BranchPrefix,
				Directory:         defaults.Directory,
				WorktrunkCommands: defaults.WorktrunkCommands,
				CopyIgnored:       defaults.CopyIgnored,
				TimeoutMs:         defaults.TimeoutMs,
			}
			got, err := CleanStore(context.Background(), types.OrchDir(dir), opened, testprobe.Process{}, presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), control.NewPrompts(), worktreeConfig, logtest.Discard{}, params, time.UnixMilli(1_800_000_000_000), run.Exec)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
			if err := opened.Close(); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

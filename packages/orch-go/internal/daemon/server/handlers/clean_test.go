package handlers

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type cleanTestLogger struct{}

func (cleanTestLogger) SetLevel(types.LogLevel)                                    {}
func (cleanTestLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (cleanTestLogger) Warn(string, map[string]types.LogValue, *types.LogContext)  {}
func (cleanTestLogger) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (cleanTestLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (cleanTestLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}
func (cleanTestLogger) ForCorrelation(string) types.Logger                         { return cleanTestLogger{} }
func (cleanTestLogger) ForAgent(string) types.Logger                               { return cleanTestLogger{} }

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
			opened, err := store.Open(context.Background(), dir, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defaults := settings.SettingsDefaults().Worktrees
			worktreeConfig := types.WorktreeConfig{
				Provider:          types.WorktreeProviderId(defaults.Provider),
				BranchPrefix:      defaults.BranchPrefix,
				Directory:         defaults.Directory,
				WorktrunkCommands: defaults.WorktrunkCommands,
				CopyIgnored:       defaults.CopyIgnored,
				TimeoutMs:         defaults.TimeoutMs,
			}
			got, err := CleanStore(context.Background(), types.OrchDir(dir), opened, worktreeConfig, cleanTestLogger{}, params, time.UnixMilli(1_800_000_000_000), run.Exec)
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

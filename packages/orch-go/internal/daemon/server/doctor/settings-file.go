package doctor

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// checkSpawnLimits reports whether the configured per-space caps fit under the total fleet cap.
func checkSpawnLimits(_ context.Context, configured *types.OrchSettings) types.CheckResult {
	c := check{"spawn-limits", "Spawn limits"}
	violations := make([]string, 0)
	if configured != nil && configured.Fleet.MaxAgentsTotal.Set {
		spaces := slices.Sorted(maps.Keys(configured.Fleet.MaxAgentsPerSpace))
		for _, space := range spaces {
			cap := configured.Fleet.MaxAgentsPerSpace[space]
			if cap > configured.Fleet.MaxAgentsTotal.Value {
				violations = append(violations, fmt.Sprintf("fleet.max_agents_per_space.%s (%d) exceeds fleet.max_agents_total (%d)", space, cap, configured.Fleet.MaxAgentsTotal.Value))
			}
		}
	}
	if len(violations) == 0 {
		return c.verdict(nil, "spawn limits are satisfiable")
	}
	return c.warn(strings.Join(violations, "; "))
}

// checkCommandLocks reports whether every enabled harness asks orchd's tool gate before a shell command runs.
func checkCommandLocks(_ context.Context, configured *types.OrchSettings, gatesCommands func(adapterID types.AdapterId) bool) types.CheckResult {
	label := "Command locks"
	count := 0
	if configured != nil {
		count = len(policy.GatedPatterns(*configured))
	}
	if configured == nil || count == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "command-locks", Label: label, Status: types.CheckStatusSkip, Detail: "no locked_commands, gated_commands or denied_commands configured"}}
	}
	open := make([]string, 0)
	for _, id := range configured.Enabled.Adapters {
		if !gatesCommands(id) {
			open = append(open, string(id))
		}
	}
	if len(open) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "command-locks", Label: label, Status: types.CheckStatusOk, Detail: fmt.Sprintf("%d command pattern(s): every enabled harness asks orchd's tool gate", count)}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "command-locks", Label: label, Status: types.CheckStatusWarn, Detail: fmt.Sprintf("%s cannot gate commands: an agent there runs locked, gated and denied commands freely", strings.Join(open, ", "))}}
}

// checkSettingsFile checks settings.json and offers its automatic repair when one is available.
func checkSettingsFile(ctx context.Context, reg *settings.Registry, orchDir types.OrchDir) (result types.CheckResult) {
	file := string(settings.SettingsPath(string(orchDir)))
	if _, err := os.Stat(file); err != nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "settings", Label: "Settings validity", Status: types.CheckStatusOk, Detail: "no settings.json"}}
	}
	return settingsFileResult(ctx, reg, orchDir, file)
}

// settingsFailure is a failed settings check that says why.
func settingsFailure(detail string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "settings", Label: "Settings validity", Status: types.CheckStatusFail, Detail: detail}}
}

// settingsFileResult reads settings.json's defects and ignored keys and rules on them.
func settingsFileResult(ctx context.Context, reg *settings.Registry, orchDir types.OrchDir, file string) types.CheckResult {
	defects, err := settings.SettingsDefects(reg, file)
	if err != nil {
		return settingsFailure(err.Error())
	}
	ignored, err := settings.IgnoredSettingsKeys(reg, file)
	if err != nil {
		return settingsFailure(err.Error())
	}
	if len(defects) == 0 && len(ignored) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "settings", Label: "Settings validity", Status: types.CheckStatusWarn, Detail: fmt.Sprintf("this orch ignores %s: another orch build wrote them, newer or older. Delete them from %s once no build you run reads them", strings.Join(ignored, ", "), file)}}
	}
	if len(defects) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "settings", Label: "Settings validity", Status: types.CheckStatusOk, Detail: file}}
	}
	return settingsDefectResult(ctx, reg, orchDir, defects)
}

// settingsDefectResult fails on settings.json's defects, offering the automatic repair when one is available.
func settingsDefectResult(ctx context.Context, reg *settings.Registry, orchDir types.OrchDir, defects []types.SettingsDefect) types.CheckResult {
	repair, err := settings.AutomaticSettingsRepair(ctx, reg, settings.FileSettingsManager(reg, orchDir))
	if err != nil {
		return settingsFailure(err.Error())
	}
	fixHint := "orch settings"
	if repair != nil {
		fixHint = "orch doctor --fix, or by hand: orch settings"
	}
	count := len(defects)
	keyWord := "keys"
	if count == 1 {
		keyWord = "key"
	}
	headline := fmt.Sprintf("%d %s cannot be read; fix: %s (settings.json)", count, keyWord, fixHint)
	details := make([]string, 0, count)
	for _, defect := range defects {
		details = append(details, settingsDefectLine(defect))
	}
	result := settingsFailure(headline + "\n    " + strings.Join(details, "\n    "))
	if repair != nil {
		result.Fix = &orchd.CheckFix{Description: "Repair settings.json (" + strings.Join(repair.Changes, "; ") + ")"}
		result.Apply = repair.Apply
	}
	return result
}

// settingsDefectLine describes one defect: its key, its value, the problem and any suggestion.
func settingsDefectLine(defect types.SettingsDefect) string {
	key := defect.Path
	if key == "" {
		key = "(whole file)"
	}
	problem := defect.Problem
	if expected, err := schema.Decode(defect.Expected); err == nil {
		problem = "expected " + settings.DisplayTree(expected)
	}
	suggestion := ""
	if defect.Suggestion.Set {
		suggestion = "; did you mean " + defect.Suggestion.Value + "?"
	}
	return fmt.Sprintf("%s = %s  %s%s", key, settings.DisplayTree(defect.Value), problem, suggestion)
}

// isDrvFsPath reports whether resolved is under WSL's DrvFs mount root.
func isDrvFsPath(resolved string) bool {
	return strings.HasPrefix(strings.ToLower(resolved), "/mnt/")
}

// checkOrchDirLocation reports whether ORCH_DIR is on a filesystem suitable for SQLite WAL.
func checkOrchDirLocation(_ context.Context, getenv func(string) string, orchDir types.OrchDir) types.CheckResult {
	c := check{"orchdir-location", "ORCH_DIR location"}
	resolved, err := filepath.EvalSymlinks(string(orchDir))
	if err != nil {
		absolute, absErr := filepath.Abs(string(orchDir))
		if absErr == nil {
			resolved = absolute
		} else {
			resolved = filepath.Clean(string(orchDir))
		}
	}
	if resolved == "" {
		resolved = filepath.Clean(string(orchDir))
	}
	if !host.IsWsl(host.Release(), getenv("WSL_DISTRO_NAME")) || !isDrvFsPath(resolved) {
		return c.verdict(nil, "ORCH_DIR is on the Linux filesystem")
	}
	return c.warn(fmt.Sprintf("ORCH_DIR resolves to %s; move $ORCH_DIR onto the Linux filesystem (e.g. under $HOME) because SQLite WAL on DrvFs (/mnt) is slow and unsafe", resolved))
}

// onWorktreeProvider runs a worktree check on the configured provider, skipped when there is no settings.json.
func onWorktreeProvider(ctx context.Context, c check, getenv func(string) string, configured *types.OrchSettings, runner run.Runner, judge func(types.WorktreeProvider) types.CheckResult) (types.CheckResult, error) {
	if configured == nil {
		return c.skip("no settings.json"), nil
	}
	provider, err := worktrees.WorktreeProvider(getenv, configured.Worktrees.Provider, configured.Worktrees, worktrees.RunWorktreeCommand(ctx, runner))
	if err != nil {
		return types.CheckResult{}, err
	}
	return judge(provider), nil
}

// checkWorktreeProvider reports whether the configured worktree tool is available on this machine.
func checkWorktreeProvider(ctx context.Context, getenv func(string) string, configured *types.OrchSettings, runner run.Runner) (types.CheckResult, error) {
	c := check{"worktree-provider", "Worktree provider"}
	return onWorktreeProvider(ctx, c, getenv, configured, runner, func(provider types.WorktreeProvider) types.CheckResult {
		reason := provider.Unavailable()
		if reason == nil {
			return c.verdict(nil, string(provider.ID())+" is available")
		}
		return c.fail(*reason)
	})
}

// checkWorktreeGitignore reports whether the configured repository-local worktree directory is ignored by git.
func checkWorktreeGitignore(ctx context.Context, getenv func(string) string, configured *types.OrchSettings, project string, runner run.Runner) (types.CheckResult, error) {
	c := check{"worktree-gitignore", "Worktree gitignore"}
	return onWorktreeProvider(ctx, c, getenv, configured, runner, func(worktreeProvider types.WorktreeProvider) types.CheckResult {
		directory := worktreeProvider.RepositoryDirectory()
		if directory == nil {
			return c.skip(fmt.Sprintf("%s keeps worktrees outside the repository", configured.Worktrees.Provider))
		}
		worktreesPath := filepath.Join(project, *directory)
		if _, err := os.Stat(worktreesPath); err != nil {
			return c.skip(fmt.Sprintf("%s does not exist", *directory))
		}
		ok, _ := commandOutput(ctx, "git", []string{"-C", project, "check-ignore", "-q", *directory}, runner)
		if ok {
			return c.verdict(nil, *directory+" is gitignored")
		}
		return c.warn(fmt.Sprintf("%s is not gitignored; fix: printf '\\n%s/\\n' >> .gitignore", *directory, *directory))
	})
}

// checkProjectSettings reports whether the asking CLI's project settings are valid.
func checkProjectSettings(_ context.Context, project *types.ProjectSettings) types.CheckResult {
	id := "project-settings"
	label := "Project settings"
	if project == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusSkip, Detail: "settings unavailable"}}
	}
	if !project.File.Set {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "this directory holds the global file, so it has no project file"}}
	}
	if project.State.Kind == "none" {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "no " + project.File.Value}}
	}
	if project.State.Kind == "invalid" {
		message := ""
		if project.State.Message.Set {
			message = project.State.Message.Value
		}
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: message + "\nThe global settings apply until it is fixed."}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: project.File.Value}}
}

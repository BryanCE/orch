package doctor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// CheckSpawnLimits reports whether the configured per-space caps fit under the total fleet cap.
func CheckSpawnLimits(ctx context.Context, configured *types.OrchSettings) types.CheckResult {
	_ = ctx
	violations := make([]string, 0)
	if configured != nil && configured.Fleet.MaxAgentsTotal != nil {
		spaces := make([]string, 0, len(configured.Fleet.MaxAgentsPerSpace))
		for space := range configured.Fleet.MaxAgentsPerSpace {
			spaces = append(spaces, space)
		}
		sort.Strings(spaces)
		for _, space := range spaces {
			cap := configured.Fleet.MaxAgentsPerSpace[space]
			if cap > *configured.Fleet.MaxAgentsTotal {
				violations = append(violations, fmt.Sprintf("fleet.max_agents_per_space.%s (%d) exceeds fleet.max_agents_total (%d)", space, cap, *configured.Fleet.MaxAgentsTotal))
			}
		}
	}
	if len(violations) == 0 {
		return types.CheckResult{ID: "spawn-limits", Label: "Spawn limits", Status: types.CheckStatusOk, Detail: "spawn limits are satisfiable"}
	}
	return types.CheckResult{ID: "spawn-limits", Label: "Spawn limits", Status: types.CheckStatusWarn, Detail: strings.Join(violations, "; ")}
}

// CheckCommandLocks reports whether every enabled harness asks orchd's tool gate before a shell command runs.
func CheckCommandLocks(ctx context.Context, configured *types.OrchSettings, gatesCommands func(adapterID string) bool) types.CheckResult {
	_ = ctx
	label := "Command locks"
	count := 0
	if configured != nil {
		count = len(policy.GatedPatterns(*configured))
	}
	if configured == nil || count == 0 {
		return types.CheckResult{ID: "command-locks", Label: label, Status: types.CheckStatusSkip, Detail: "no locked_commands, gated_commands or denied_commands configured"}
	}
	open := make([]string, 0)
	for _, id := range configured.Enabled.Adapters {
		if !gatesCommands(string(id)) {
			open = append(open, string(id))
		}
	}
	if len(open) == 0 {
		return types.CheckResult{ID: "command-locks", Label: label, Status: types.CheckStatusOk, Detail: fmt.Sprintf("%d command pattern(s): every enabled harness asks orchd's tool gate", count)}
	}
	return types.CheckResult{ID: "command-locks", Label: label, Status: types.CheckStatusWarn, Detail: fmt.Sprintf("%s cannot gate commands: an agent there runs locked, gated and denied commands freely", strings.Join(open, ", "))}
}

// CheckSettingsFile checks settings.json and offers its automatic repair when one is available.
func CheckSettingsFile(ctx context.Context, orchDir types.OrchDir) (result types.CheckResult) {
	_ = ctx
	file := string(settings.SettingsPath(string(orchDir)))
	if _, err := os.Stat(file); err != nil {
		if os.IsNotExist(err) {
			return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusOk, Detail: "no settings.json"}
		}
		return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusFail, Detail: util.ErrorMessage(err)}
	}
	try := func() types.CheckResult {
		defects, err := settings.SettingsDefects(file)
		if err != nil {
			return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusFail, Detail: util.ErrorMessage(err)}
		}
		ignored, err := settings.IgnoredSettingsKeys(file)
		if err != nil {
			return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusFail, Detail: util.ErrorMessage(err)}
		}
		if len(defects) == 0 && len(ignored) > 0 {
			return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusWarn, Detail: fmt.Sprintf("this orch ignores %s: another orch build wrote them, newer or older. Delete them from %s once no build you run reads them", strings.Join(ignored, ", "), file)}
		}
		if len(defects) == 0 {
			return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusOk, Detail: file}
		}
		repair, err := settings.AutomaticSettingsRepair(settings.FileSettingsManager(orchDir))
		if err != nil {
			return types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusFail, Detail: util.ErrorMessage(err)}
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
			key := defect.Path
			if key == "" {
				key = "(whole file)"
			}
			problem := defect.Problem
			if len(defect.Expected) > 0 {
				var expected any
				if json.Unmarshal(defect.Expected, &expected) == nil {
					problem = "expected " + settings.DisplayValue(expected)
				}
			}
			suggestion := ""
			if defect.Suggestion != nil {
				suggestion = "; did you mean " + *defect.Suggestion + "?"
			}
			details = append(details, fmt.Sprintf("%s = %s  %s%s", key, settings.DisplayValue(defect.Value), problem, suggestion))
		}
		result := types.CheckResult{ID: "settings", Label: "Settings validity", Status: types.CheckStatusFail, Detail: headline + "\n    " + strings.Join(details, "\n    ")}
		if repair != nil {
			result.Fix = &types.FixDescriptor{Description: "Repair settings.json (" + strings.Join(repair.Changes, "; ") + ")", Apply: repair.Apply}
		}
		return result
	}
	return try()
}

// IsDrvFsPath reports whether resolved is under WSL's DrvFs mount root.
func IsDrvFsPath(resolved string) bool {
	return strings.HasPrefix(strings.ToLower(resolved), "/mnt/")
}

// CheckOrchDirLocation reports whether ORCH_DIR is on a filesystem suitable for SQLite WAL.
func CheckOrchDirLocation(ctx context.Context, getenv func(string) string, orchDir types.OrchDir) types.CheckResult {
	_ = ctx
	resolved, err := filepath.EvalSymlinks(string(orchDir))
	if err != nil {
		resolved, _ = filepath.Abs(string(orchDir))
	}
	if resolved == "" {
		resolved = filepath.Clean(string(orchDir))
	}
	if !host.IsWsl(host.Release(), getenv("WSL_DISTRO_NAME")) || !IsDrvFsPath(resolved) {
		return types.CheckResult{ID: "orchdir-location", Label: "ORCH_DIR location", Status: types.CheckStatusOk, Detail: "ORCH_DIR is on the Linux filesystem"}
	}
	return types.CheckResult{ID: "orchdir-location", Label: "ORCH_DIR location", Status: types.CheckStatusWarn, Detail: fmt.Sprintf("ORCH_DIR resolves to %s; move $ORCH_DIR onto the Linux filesystem (e.g. under $HOME) because SQLite WAL on DrvFs (/mnt) is slow and unsafe", resolved)}
}

// CheckWorktreeProvider reports whether the configured worktree tool is available on this machine.
func CheckWorktreeProvider(ctx context.Context, getenv func(string) string, configured *types.OrchSettings, runner run.Runner) (types.CheckResult, error) {
	label := "Worktree provider"
	if configured == nil {
		return types.CheckResult{ID: "worktree-provider", Label: label, Status: types.CheckStatusSkip, Detail: "no settings.json"}, nil
	}
	provider, err := worktrees.WorktreeProvider(getenv, configured.Worktrees.Provider, configured.Worktrees, worktrees.RunWorktreeCommand(runner))
	if err != nil {
		return types.CheckResult{}, err
	}
	reason := provider.Unavailable()
	if reason == nil {
		return types.CheckResult{ID: "worktree-provider", Label: label, Status: types.CheckStatusOk, Detail: string(provider.ID()) + " is available"}, nil
	}
	return types.CheckResult{ID: "worktree-provider", Label: label, Status: types.CheckStatusFail, Detail: *reason}, nil
}

// CheckWorktreeGitignore reports whether the configured repository-local worktree directory is ignored by git.
func CheckWorktreeGitignore(ctx context.Context, getenv func(string) string, configured *types.OrchSettings, project string, runner run.Runner) types.CheckResult {
	if configured == nil {
		return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusSkip, Detail: "no settings.json"}
	}
	worktreeProvider, err := worktrees.WorktreeProvider(getenv, configured.Worktrees.Provider, configured.Worktrees, worktrees.RunWorktreeCommand(runner))
	if err != nil {
		return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusFail, Detail: err.Error()}
	}
	directory := worktreeProvider.RepositoryDirectory()
	if directory == nil {
		return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusSkip, Detail: fmt.Sprintf("%s keeps worktrees outside the repository", configured.Worktrees.Provider)}
	}
	worktreesPath := filepath.Join(project, *directory)
	if _, err := os.Stat(worktreesPath); err != nil {
		if os.IsNotExist(err) {
			return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusSkip, Detail: fmt.Sprintf("%s does not exist", *directory)}
		}
		return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusWarn, Detail: err.Error()}
	}
	ok, _ := CommandOutput(ctx, "git", []string{"-C", project, "check-ignore", "-q", *directory}, runner)
	if ok {
		return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusOk, Detail: *directory + " is gitignored"}
	}
	return types.CheckResult{ID: "worktree-gitignore", Label: "Worktree gitignore", Status: types.CheckStatusWarn, Detail: fmt.Sprintf("%s is not gitignored; fix: printf '\\n%s/\\n' >> .gitignore", *directory, *directory)}
}

// CheckProjectSettings reports whether the asking CLI's project settings are valid.
func CheckProjectSettings(ctx context.Context, project *types.ProjectSettings) types.CheckResult {
	_ = ctx
	id := "project-settings"
	label := "Project settings"
	if project == nil {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusSkip, Detail: "settings unavailable"}
	}
	if project.File == nil {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "this directory holds the install file, so it has no project file"}
	}
	if project.State.Kind == "none" {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "no " + *project.File}
	}
	if project.State.Kind == "invalid" {
		message := ""
		if project.State.Message != nil {
			message = *project.State.Message
		}
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusFail, Detail: message + "\nThe install settings apply until it is fixed."}
	}
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: *project.File}
}

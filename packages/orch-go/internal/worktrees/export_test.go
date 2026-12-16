package worktrees

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

var GitWorktrees = gitWorktrees

var IncludedIgnored = includedIgnored
var LinkedWorktrees = linkedWorktrees
func WorktrunkWorktrees(getenv func(string) string, config types.WorktreeConfig, exec types.WorktreeExec) types.WorktreeProvider {
	return worktrunkWorktrees(getenv, config, exec).handle()
}

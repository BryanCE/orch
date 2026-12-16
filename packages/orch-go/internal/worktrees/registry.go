package worktrees

import (
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// WorktreeProvider is the one way core reaches a worktree provider. getenv is read by the providers that
// look a tool up on PATH.
func WorktreeProvider(getenv func(string) string, id types.WorktreeProviderId, config types.WorktreeConfig, exec types.WorktreeExec) (types.WorktreeProvider, error) {
	switch id {
	case orchd.Git:
		return types.LendWorktreeProvider(gitWorktrees(config, exec)), nil
	case orchd.Worktrunk:
		return types.LendWorktreeProvider(worktrunkWorktrees(getenv, config, exec)), nil
	}
	return types.WorktreeProvider{}, errors.New("PROVIDERS[id] is not a function")
}

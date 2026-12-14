package worktrees

import (
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// WorktreeProvider is the one way core reaches a worktree provider. getenv is read by the providers that
// look a tool up on PATH.
func WorktreeProvider(getenv func(string) string, id types.WorktreeProviderId, config types.WorktreeConfig, exec types.WorktreeExec) (types.WorktreeProvider, error) {
	switch id {
	case types.WorktreeProviderIdGit:
		return gitWorktrees(config, exec), nil
	case types.WorktreeProviderIdWorktrunk:
		return WorktrunkWorktrees(getenv, config, exec), nil
	}
	return nil, errors.New("PROVIDERS[id] is not a function")
}

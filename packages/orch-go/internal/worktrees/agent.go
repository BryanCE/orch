package worktrees

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// WorktreeIntent is a launch that wants worktrees: which tool makes them, and how it is configured.
type WorktreeIntent struct {
	Provider types.WorktreeProviderId
	Config   types.WorktreeConfig
}

// PlacedWorktree is where one agent starts, and the worktree it starts in.
type PlacedWorktree struct {
	Cwd      string              `json:"cwd"`
	Worktree types.AgentWorktree `json:"worktree"`
}

// provisionFrom brings the gitignored files of the checkout from into the new worktree at worktree.
func provisionFrom(provider types.WorktreeProvider, from, worktree, base string, runner run.Runner) error {
	source, err := CheckoutRoot(from, runner)
	if err != nil {
		return err
	}
	return provider.Provision(types.WorktreeProvisionRequest{Source: source, Worktree: worktree, Base: base})
}

// CreateAgentWorktree forks a worktree off whatever is checked out at from and names its branch after the
// agent. A branch left by an earlier agent of this name is refused here, before the tool's own error: it
// holds work nobody has reviewed.
func CreateAgentWorktree(getenv func(string) string, intent WorktreeIntent, from, name string, exec types.WorktreeExec, runner run.Runner) (PlacedWorktree, error) {
	root, err := RepositoryCommonRoot(from)
	if err != nil {
		return PlacedWorktree{}, err
	}
	base, err := CheckedOutBranch(from, runner)
	if err != nil {
		return PlacedWorktree{}, err
	}
	branch := intent.Config.BranchPrefix + name
	taken, err := BranchExists(root, branch, runner)
	if err != nil {
		return PlacedWorktree{}, err
	}
	if taken {
		return PlacedWorktree{}, fmt.Errorf("Branch %s is left over from an earlier agent. Land it with 'orch review', clear it with 'orch clean --worktrees', or use another name.", branch)
	}
	provider, err := WorktreeProvider(getenv, intent.Provider, intent.Config, exec)
	if err != nil {
		return PlacedWorktree{}, err
	}
	created, err := provider.Create(types.WorktreeCreateRequest{From: from, Root: root, Name: name, Branch: branch, Base: base})
	if err != nil {
		return PlacedWorktree{}, err
	}
	if intent.Config.CopyIgnored {
		if err := provisionFrom(provider, from, created, base, runner); err != nil {
			// An agent in half a workspace fails later and somewhere less obvious.
			if removeErr := provider.Remove(types.WorktreeRemoveRequest{Root: root, Worktree: created, Branch: branch, Discard: true}); removeErr != nil {
				return PlacedWorktree{}, removeErr
			}
			return PlacedWorktree{}, fmt.Errorf("Could not bring gitignored files into %s: %s", created, err.Error())
		}
	}
	subdirectory, err := CheckoutSubdirectory(from, runner)
	if err != nil {
		return PlacedWorktree{}, err
	}
	return PlacedWorktree{
		Cwd:      filepath.Join(created, subdirectory),
		Worktree: types.AgentWorktree{Path: created, Branch: branch, Base: base, Provider: intent.Provider},
	}, nil
}

// discardFresh removes a worktree this launch made, through the tool that made it.
func discardFresh(getenv func(string) string, worktree types.AgentWorktree, config types.WorktreeConfig, runner run.Runner) error {
	provider, err := WorktreeProvider(getenv, worktree.Provider, config, RunWorktreeCommand(runner))
	if err != nil {
		return err
	}
	root, err := RepositoryCommonRoot(worktree.Path)
	if err != nil {
		return err
	}
	return provider.Remove(types.WorktreeRemoveRequest{Root: root, Worktree: worktree.Path, Branch: worktree.Branch, Discard: true})
}

// DiscardFreshWorktree undoes a worktree this launch made and nothing has run in. Best effort: a leftover
// is what `orch clean --worktrees` exists for.
func DiscardFreshWorktree(getenv func(string) string, worktree types.AgentWorktree, config types.WorktreeConfig, warn func(string), runner run.Runner) {
	if err := discardFresh(getenv, worktree, config, runner); err != nil {
		warn(fmt.Sprintf("could not remove %s: %s", worktree.Path, err.Error()))
	}
}

// ListAgentWorktrees returns every worktree orch made in a repository, whichever tool made it and wherever
// that tool put it: orch's are the ones on a branch under its prefix.
func ListAgentWorktrees(root, branchPrefix string, runner run.Runner) ([]string, error) {
	linked, err := LinkedWorktrees(root, RunWorktreeCommand(runner))
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for _, worktree := range linked {
		if worktree.Branch != nil && strings.HasPrefix(*worktree.Branch, branchPrefix) {
			paths = append(paths, worktree.Path)
		}
	}
	return paths, nil
}

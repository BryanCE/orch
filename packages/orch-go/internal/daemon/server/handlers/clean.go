package handlers

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// liveWorktreeOwner reports whether worktreePath belongs to a live agent worktree.
func liveWorktreeOwner(worktreePath string, liveWorktrees []string) bool {
	resolved, err := filepath.Abs(worktreePath)
	if err != nil {
		return false
	}
	return slices.Contains(liveWorktrees, resolved)
}

// CleanStore removes malformed and expired presence records and stale store rows, and optionally sweeps orphan worktrees.
func CleanStore(ctx context.Context, thisHost hosts.Here, directory types.OrchDir, db *store.Store, probe processidentity.InstanceProbe, book *presence.Book, prompts *control.Prompts, config types.WorktreeConfig, logger types.Logger, params orchd.CleanBody, now time.Time, runner run.Runner) (orchd.CleanResult, error) {
	malformed, err := presence.ReapMalformedPresenceDirs(directory)
	if err != nil {
		return orchd.CleanResult{}, err
	}
	closed, err := book.CloseOutboxForDeadTargets(ctx)
	if err != nil {
		return orchd.CleanResult{}, err
	}
	reaped := []string{}
	removed := []string{}
	if params.All {
		reaped, err = book.ReapDeadAgentRecords(ctx, prompts, 0, now.UnixMilli())
		if err != nil {
			return orchd.CleanResult{}, err
		}
		removed, err = book.ReapExpiredPresenceDirs(ctx, now)
		if err != nil {
			return orchd.CleanResult{}, err
		}
	}
	live, err := store.LivePresenceHolders(ctx, thisHost, directory, probe)
	if err != nil {
		return orchd.CleanResult{}, err
	}
	var cleaned *orchd.WorktreesCleaned
	if params.WorktreesIn.Set {
		value, err := cleanWorktrees(ctx, thisHost, db, book, config, params.WorktreesIn.Value, params.All, logger, runner)
		if err != nil {
			return orchd.CleanResult{}, err
		}
		cleaned = &value
	}
	liveHolders := append(append([]string{}, live.Workers...), live.Registered...)
	return orchd.CleanResult{Malformed: malformed, Closed: float64(closed), Reaped: reaped, Removed: removed, LiveHolders: liveHolders, Worktrees: cleaned}, nil
}

func cleanWorktrees(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, config types.WorktreeConfig, from string, all bool, logger types.Logger, runner run.Runner) (orchd.WorktreesCleaned, error) {
	root, err := worktrees.RepositoryCommonRoot(from)
	if err != nil {
		return orchd.NewWorktreesCleanedRefused(orchd.WorktreesRefused{Refused: err.Error()})
	}
	baseBranch, err := worktrees.CheckedOutBranch(ctx, root, runner)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	paths, err := worktrees.ListAgentWorktrees(ctx, root, config.BranchPrefix, runner)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	exec := worktrees.RunWorktreeCommand(ctx, runner)
	provider, err := worktrees.WorktreeProvider(os.Getenv, config.Provider, config, exec)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	live, err := liveWorktreePaths(ctx, thisHost, db, book)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	cleaned := []orchd.WorktreeCleaned{}
	for _, path := range paths {
		if liveWorktreeOwner(path, live) {
			continue
		}
		cleaned = append(cleaned, cleanOneWorktree(ctx, path, root, baseBranch, all, provider, logger, runner))
	}
	return orchd.NewWorktreesCleanedCleaned(orchd.WorktreesCleanedDone{Found: int64(len(paths)), Cleaned: cleaned})
}

func liveWorktreePaths(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book) ([]string, error) {
	entries, err := book.LoadPresence(ctx)
	if err != nil {
		return nil, err
	}
	agents, err := db.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	ids := []types.AgentId{}
	for _, agent := range agents {
		if entry, ok := entries[string(agent.ID)]; ok && entry.Liveness != orchd.LivenessDead {
			ids = append(ids, agent.ID)
		}
	}
	stringIDs := make([]string, len(ids))
	for i, id := range ids {
		stringIDs[i] = string(id)
	}
	here, err := processplace.HereAgents(ctx, thisHost, db, stringIDs)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for _, agent := range here {
		worktree, err := db.WorktreeOf(ctx, agent)
		if err != nil {
			return nil, err
		}
		if worktree != nil {
			resolved, err := filepath.Abs(worktree.Path)
			if err != nil {
				return nil, err
			}
			paths = append(paths, resolved)
		}
	}
	return paths, nil
}

func cleanOneWorktree(ctx context.Context, path, root, baseBranch string, all bool, provider types.WorktreeProvider, logger types.Logger, runner run.Runner) orchd.WorktreeCleaned {
	var branch orchd.Optional[string]
	outcome := orchd.WorktreeCleanedOutcomeRemoved
	var reason orchd.Optional[string]
	checked, err := worktrees.CheckedOutBranch(ctx, path, runner)
	if err == nil {
		branch = orchd.Some(checked)
		var held string
		held, err = worktrees.WorktreeHeldWork(ctx, path, baseBranch, runner)
		if err == nil && held != "" {
			reason = orchd.Some(held)
			if !all {
				outcome = orchd.WorktreeCleanedOutcomeKept
				return orchd.WorktreeCleaned{Path: path, Branch: branch, Outcome: outcome, Reason: reason}
			}
			outcome = orchd.WorktreeCleanedOutcomeDiscarded
		}
		if err == nil {
			err = provider.Remove(types.WorktreeRemoveRequest{Root: root, Worktree: path, Branch: checked, Discard: outcome == orchd.WorktreeCleanedOutcomeDiscarded})
		}
	}
	if err != nil {
		message := err.Error()
		logger.Error("clean.worktree-failed", orchlog.Text("path", path), orchlog.Text("error", message))
		return orchd.WorktreeCleaned{Path: path, Branch: branch, Outcome: orchd.WorktreeCleanedOutcomeFailed, Reason: orchd.Some(message)}
	}
	return orchd.WorktreeCleaned{Path: path, Branch: branch, Outcome: outcome, Reason: reason}
}

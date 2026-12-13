package handlers

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// LiveWorktreeOwner reports whether worktreePath belongs to a live agent worktree.
func LiveWorktreeOwner(worktreePath string, liveWorktrees []string) bool {
	resolved, err := filepath.Abs(worktreePath)
	if err != nil {
		return false
	}
	for _, live := range liveWorktrees {
		candidate, err := filepath.Abs(live)
		if err == nil && resolved == candidate {
			return true
		}
	}
	return false
}

// CleanStore removes malformed and expired presence records and stale store rows, and optionally sweeps orphan worktrees.
func CleanStore(ctx context.Context, directory types.OrchDir, db *store.Store, config types.WorktreeConfig, logger types.Logger, params orchd.CleanBody, now time.Time, runner run.Runner) (orchd.CleanResult, error) {
	malformed, err := presence.ReapMalformedPresenceDirs(directory)
	if err != nil {
		return orchd.CleanResult{}, err
	}
	closed, err := presence.CloseOutboxForDeadTargets(ctx, db)
	if err != nil {
		return orchd.CleanResult{}, err
	}
	reaped := []string{}
	removed := []string{}
	if params.All {
		reaped, err = presence.ReapDeadAgentRecords(ctx, db, 0, now.UnixMilli())
		if err != nil {
			return orchd.CleanResult{}, err
		}
		removed, err = presence.ReapExpiredPresenceDirs(ctx, directory, db, now)
		if err != nil {
			return orchd.CleanResult{}, err
		}
	}
	live := store.LivePresenceHolders(string(directory))
	var cleaned *orchd.WorktreesCleaned
	if params.WorktreesIn != nil {
		value, err := cleanWorktrees(ctx, db, config, *params.WorktreesIn, params.All, logger, runner)
		if err != nil {
			return orchd.CleanResult{}, err
		}
		cleaned = &value
	}
	liveHolders := append(append([]string{}, live.Workers...), live.Registered...)
	return orchd.CleanResult{Malformed: malformed, Closed: float64(closed), Reaped: reaped, Removed: removed, LiveHolders: liveHolders, Worktrees: cleaned}, nil
}

func cleanWorktrees(ctx context.Context, db *store.Store, config types.WorktreeConfig, from string, all bool, logger types.Logger, runner run.Runner) (orchd.WorktreesCleaned, error) {
	root, err := worktrees.RepositoryCommonRoot(from)
	if err != nil {
		var result orchd.WorktreesCleaned
		if err := result.FromWorktreesCleaned0(orchd.WorktreesCleaned0{Refused: err.Error()}); err != nil {
			return orchd.WorktreesCleaned{}, err
		}
		return result, nil
	}
	baseBranch, err := worktrees.CheckedOutBranch(root, runner)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	paths, err := worktrees.ListAgentWorktrees(root, config.BranchPrefix, runner)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	exec := worktrees.RunWorktreeCommand(runner)
	provider, err := worktrees.WorktreeProvider(os.Getenv, config.Provider, config, exec)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	live, err := liveWorktreePaths(ctx, db)
	if err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	cleaned := []orchd.WorktreeCleaned{}
	for _, path := range paths {
		if LiveWorktreeOwner(path, live) {
			continue
		}
		cleaned = append(cleaned, cleanOneWorktree(path, root, baseBranch, all, provider, logger, runner))
	}
	var result orchd.WorktreesCleaned
	if err := result.FromWorktreesCleaned1(orchd.WorktreesCleaned1{Found: int64(len(paths)), Cleaned: cleaned}); err != nil {
		return orchd.WorktreesCleaned{}, err
	}
	return result, nil
}

func liveWorktreePaths(ctx context.Context, db *store.Store) ([]string, error) {
	entries, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return nil, err
	}
	agents, err := db.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, agent := range agents {
		if entry, ok := entries[agent.ID]; ok && entry.Liveness != orchd.LivenessDead {
			ids = append(ids, agent.ID)
		}
	}
	here, err := processplace.HereAgents(ctx, db, ids)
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

func cleanOneWorktree(path, root, baseBranch string, all bool, provider types.WorktreeProvider, logger types.Logger, runner run.Runner) orchd.WorktreeCleaned {
	var branch *string
	outcome := orchd.WorktreeCleanedOutcomeRemoved
	var reason *string
	checked, err := worktrees.CheckedOutBranch(path, runner)
	if err == nil {
		branch = &checked
		var held string
		held, err = worktrees.WorktreeHeldWork(path, baseBranch, runner)
		if err == nil && held != "" {
			reason = &held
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
		encoded, _ := json.Marshal(message)
		pathValue, _ := json.Marshal(path)
		logger.Error("clean.worktree-failed", map[string]types.LogValue{"path": types.LogValue(pathValue), "error": types.LogValue(encoded)}, nil)
		return orchd.WorktreeCleaned{Path: path, Branch: branch, Outcome: orchd.WorktreeCleanedOutcomeFailed, Reason: &message}
	}
	return orchd.WorktreeCleaned{Path: path, Branch: branch, Outcome: outcome, Reason: reason}
}

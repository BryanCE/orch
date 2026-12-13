// Review of the branches finished agents leave in their worktrees. A worktree is on the host its
// agent runs on, so that host's orchd reads, lands and removes it: this one for an agent here,
// the linked host's over its link for one there.
package handlers

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// Worktree actions orchd takes on an agent's worktree.
const (
	worktreeActionReview = "review"
	worktreeActionLand   = "land"
	worktreeActionRemove = "remove"
)

// ActOnWorktreeHere reviews, lands or removes the worktree of an agent that runs on this host. Landing
// refuses a worktree with uncommitted changes; removing discards, because a landed branch holds nothing
// to lose and `git branch -d` judges it against the root's HEAD, not its base.
func ActOnWorktreeHere(ctx context.Context, db *store.Store, config types.WorktreeConfig, agent types.HereAgent, action string, runner run.Runner) (orchd.WorktreeActed, error) {
	view, err := db.AgentView(ctx, string(agent.ID))
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	worktree, err := db.WorktreeOf(ctx, agent)
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	if view == nil || worktree == nil {
		return orchd.WorktreeActed{}, fmt.Errorf("%s has no worktree on this host", agent.ID)
	}
	root, err := worktrees.RepositoryCommonRoot(worktree.Path)
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	provider, err := worktrees.WorktreeProvider(os.Getenv, worktree.Provider, config, worktrees.RunWorktreeCommand(runner))
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	var acted orchd.WorktreeActed
	switch action {
	case worktreeActionReview:
		review, err := worktrees.WorktreeReviewSummary(worktree.Path, worktree.Base, worktree.Branch, runner)
		if err != nil {
			return orchd.WorktreeActed{}, err
		}
		err = acted.FromWorktreeActed0(orchd.WorktreeActed0{
			Action: orchd.WorktreeActed0Action(action),
			Review: orchd.WorktreeReview{Summary: review.Summary, Diff: review.Diff, CommitsAhead: int64(review.CommitsAhead)},
		})
		return acted, err
	case worktreeActionLand:
		changed, err := worktrees.WorktreeHasChanges(worktree.Path, runner)
		if err != nil {
			return orchd.WorktreeActed{}, err
		}
		if changed {
			return orchd.WorktreeActed{}, fmt.Errorf("%s has uncommitted changes in %s. Reject it with feedback so the agent commits them, or commit them there yourself.", view.Name, worktree.Path)
		}
		strategy, err := provider.Land(types.WorktreeLandRequest{Root: root, Worktree: worktree.Path, Branch: worktree.Branch, Base: worktree.Base})
		if err != nil {
			return orchd.WorktreeActed{}, err
		}
		err = acted.FromWorktreeActed1(orchd.WorktreeActed1{Action: orchd.WorktreeActed1Action(action), Strategy: orchd.WorktreeLanding(strategy)})
		return acted, err
	case worktreeActionRemove:
		if err := provider.Remove(types.WorktreeRemoveRequest{Root: root, Worktree: worktree.Path, Branch: worktree.Branch, Discard: true}); err != nil {
			return orchd.WorktreeActed{}, err
		}
		err = acted.FromWorktreeActed2(orchd.WorktreeActed2{Action: orchd.WorktreeActed2Action(action)})
		return acted, err
	default:
		return orchd.WorktreeActed{}, fmt.Errorf("unknown worktree action %s", action)
	}
}

// RemoveEmptyWorktreeHere removes a closed agent's worktree when it holds no work; one that holds work
// stays for review. Discards on removal, because nothing is held and `git branch -d` would judge the
// branch against the root's HEAD, not its base. It answers "removed", "kept" or "none".
func RemoveEmptyWorktreeHere(ctx context.Context, db *store.Store, config types.WorktreeConfig, agent types.HereAgent, runner run.Runner) (string, error) {
	worktree, err := db.WorktreeOf(ctx, agent)
	if err != nil {
		return "", err
	}
	if worktree == nil {
		return "none", nil
	}
	held, err := worktrees.WorktreeHeldWork(worktree.Path, worktree.Base, runner)
	if err != nil {
		return "", err
	}
	if held != "" {
		return "kept", nil
	}
	provider, err := worktrees.WorktreeProvider(os.Getenv, worktree.Provider, config, worktrees.RunWorktreeCommand(runner))
	if err != nil {
		return "", err
	}
	root, err := worktrees.RepositoryCommonRoot(worktree.Path)
	if err != nil {
		return "", err
	}
	if err := provider.Remove(types.WorktreeRemoveRequest{Root: root, Worktree: worktree.Path, Branch: worktree.Branch, Discard: true}); err != nil {
		return "", err
	}
	return "removed", nil
}

// WorktreeActedOn is an action taken on an agent's worktree on the host it is on. `Host` names a linked
// host; nil is this one.
type WorktreeActedOn struct {
	Host  *string
	Acted orchd.WorktreeActed
}

func actOnWorktree(ctx context.Context, state *server.DaemonState, key, action string, runner run.Runner) (WorktreeActedOn, error) {
	settings, err := server.AgentSettings(ctx, state, key)
	if err != nil {
		return WorktreeActedOn{}, err
	}
	config := settings.Worktrees
	return AtAgentHost(ctx, state, key, AgentHostActs[WorktreeActedOn]{
		Here: func(ctx context.Context, agent types.HereAgent) (WorktreeActedOn, error) {
			acted, err := ActOnWorktreeHere(ctx, state.Store.Get(), config, agent, action, runner)
			return WorktreeActedOn{Host: nil, Acted: acted}, err
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (WorktreeActedOn, error) {
			acted, err := link.Deliver[orchd.WorktreeActed](ctx, hostLink, "peer-worktree", map[string]any{"key": key, "action": action}, config.TimeoutMs)
			name := host.Name
			return WorktreeActedOn{Host: &name, Acted: acted}, err
		},
	})
}

// reviewTarget is what review calls a branch: its name past orch's prefix.
func reviewTarget(key, branch, prefix string) string {
	if strings.HasPrefix(branch, prefix) {
		return branch[len(prefix):]
	}
	if branch != "" {
		return branch
	}
	return key
}

// ReviewsOf lists every finished agent's branch that is ahead of its base. A worktree that cannot be
// read, or is on a host orch cannot reach now, is not reviewable.
func ReviewsOf(ctx context.Context, state *server.DaemonState, runner run.Runner) (wire.ReviewsResult, error) {
	db := state.Store.Get()
	entries, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return wire.ReviewsResult{}, err
	}
	all := make([]orchd.PresenceEntry, 0, len(entries))
	for _, entry := range entries {
		all = append(all, entry)
	}
	byID := shared.IndexPresenceByID(all)
	views, err := db.AgentViews(ctx)
	if err != nil {
		return wire.ReviewsResult{}, err
	}
	reviews := []orchd.ReviewItem{}
	for _, view := range views {
		settings, err := server.AgentSettings(ctx, state, view.Id)
		if err != nil {
			return wire.ReviewsResult{}, err
		}
		prefix := settings.Worktrees.BranchPrefix
		// A worktree is read where its agent runs; one on a linked host is not made yet.
		here, err := processplace.HereAgentIfAny(ctx, db, view.Id)
		if err != nil {
			return wire.ReviewsResult{}, err
		}
		var worktree *types.AgentWorktree
		if here != nil {
			worktree, err = db.WorktreeOf(ctx, *here)
			if err != nil {
				return wire.ReviewsResult{}, err
			}
		}
		entry, hasEntry := byID[view.Id]
		// Closing a finished agent is the normal end of its turn; its branch still waits for review.
		ended := view.EndedAt != nil
		adapter := view.HarnessId
		done := hasEntry && entry.Status != nil && entry.Status.State == "done"
		if worktree == nil || adapter == "" || (!ended && !done) {
			continue
		}
		read, err := actOnWorktree(ctx, state, view.Id, worktreeActionReview, runner)
		if err != nil {
			state.Services.Logger.Debug("review.unreadable", leaseLogFields(map[string]any{"key": view.Id, "error": util.ErrorMessage(err)}), nil)
			continue
		}
		kind, err := read.Acted.Kind()
		if err != nil {
			return wire.ReviewsResult{}, err
		}
		if kind != orchd.WorktreeActedKindReview {
			continue
		}
		reviewed, err := read.Acted.AsReview()
		if err != nil {
			return wire.ReviewsResult{}, err
		}
		review := reviewed.Review
		if review.CommitsAhead == 0 {
			continue
		}
		key := shared.AddressOf(view, byID)
		resultSummary := ""
		if hasEntry && entry.Result != nil && *entry.Result != "" {
			resultSummary = util.Collapse(*entry.Result)
		}
		task := ""
		if hasEntry && entry.Status != nil && entry.Status.Task != nil {
			task = *entry.Status.Task
		}
		summary := review.Summary
		if resultSummary != "" {
			summary = resultSummary
		}
		reviews = append(reviews, orchd.ReviewItem{
			Target:       reviewTarget(key, worktree.Branch, prefix),
			Key:          key,
			Branch:       worktree.Branch,
			Worktree:     worktree.Path,
			Base:         worktree.Base,
			State:        orchd.ReviewItemStateDone,
			Task:         task,
			Summary:      summary,
			Diff:         review.Diff,
			CommitsAhead: review.CommitsAhead,
			Adapter:      adapter,
			Provider:     orchd.WorktreeProvider(worktree.Provider),
			Ended:        ended,
			Host:         read.Host,
		})
	}
	return wire.ReviewsResult{Reviews: reviews}, nil
}

// AgentWorktree lands an agent's branch, or removes its worktree, where the worktree is.
func AgentWorktree(ctx context.Context, state *server.DaemonState, params wire.AgentWorktreeParams, runner run.Runner) (wire.AgentWorktreeResult, error) {
	acted, err := actOnWorktree(ctx, state, params.Key, params.Action, runner)
	return acted.Acted, err
}

// PeerWorktreeHandler is the far side of actOnWorktree: only for an agent the asking host asked this
// one to run.
func PeerWorktreeHandler(state *server.DaemonState, runner run.Runner) func(ctx context.Context, params wire.PeerWorktreeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerWorktreeResult, error) {
	return func(ctx context.Context, params wire.PeerWorktreeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerWorktreeResult, error) {
		db := state.Store.Get()
		if _, err := RequireOriginPeer(ctx, db, request, params.Key); err != nil {
			return wire.PeerWorktreeResult{}, err
		}
		settings, err := server.AgentSettings(ctx, state, params.Key)
		if err != nil {
			return wire.PeerWorktreeResult{}, err
		}
		here, err := processplace.PlaceHere(ctx, db, params.Key)
		if err != nil {
			return wire.PeerWorktreeResult{}, err
		}
		return ActOnWorktreeHere(ctx, db, settings.Worktrees, here, params.Action, runner)
	}
}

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
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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

// actOnWorktreeHere reviews, lands or removes the worktree of an agent that runs on this host. Landing
// refuses a worktree with uncommitted changes; removing discards, because a landed branch holds nothing
// to lose and `git branch -d` judges it against the root's HEAD, not its base.
func actOnWorktreeHere(ctx context.Context, db *store.Store, config types.WorktreeConfig, agent types.HereAgent, action string, runner run.Runner) (orchd.WorktreeActed, error) {
	view, err := db.AgentView(ctx, agent.ID)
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
	provider, err := worktrees.WorktreeProvider(os.Getenv, worktree.Provider, config, worktrees.RunWorktreeCommand(ctx, runner))
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	switch action {
	case worktreeActionReview:
		return reviewWorktree(ctx, *worktree, runner)
	case worktreeActionLand:
		return landWorktree(ctx, view.Name, *worktree, root, provider, runner)
	case worktreeActionRemove:
		if err := provider.Remove(types.WorktreeRemoveRequest{Root: root, Worktree: worktree.Path, Branch: worktree.Branch, Discard: true}); err != nil {
			return orchd.WorktreeActed{}, err
		}
		return orchd.NewWorktreeActedRemove(orchd.WorktreeActedRemove{Action: orchd.WorktreeActedRemoveAction(action)})
	default:
		return orchd.WorktreeActed{}, fmt.Errorf("unknown worktree action %s", action)
	}
}

// reviewWorktree reads how far a worktree's branch is ahead of its base, its last subject and its diff.
func reviewWorktree(ctx context.Context, worktree types.AgentWorktree, runner run.Runner) (orchd.WorktreeActed, error) {
	review, err := worktrees.WorktreeReviewSummary(ctx, worktree.Path, worktree.Base, worktree.Branch, runner)
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	return orchd.NewWorktreeActedReview(orchd.WorktreeActedReview{
		Action: orchd.WorktreeActedReviewAction(worktreeActionReview),
		Review: orchd.WorktreeReview{Summary: review.Summary, Diff: review.Diff, CommitsAhead: int64(review.CommitsAhead)},
	})
}

// landWorktree lands a worktree's branch on its base, refusing one with uncommitted changes.
func landWorktree(ctx context.Context, name string, worktree types.AgentWorktree, root string, provider types.WorktreeProvider, runner run.Runner) (orchd.WorktreeActed, error) {
	changed, err := worktrees.WorktreeHasChanges(ctx, worktree.Path, runner)
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	if changed {
		return orchd.WorktreeActed{}, fmt.Errorf("%s has uncommitted changes in %s. Reject it with feedback so the agent commits them, or commit them there yourself.", name, worktree.Path)
	}
	strategy, err := provider.Land(types.WorktreeLandRequest{Root: root, Worktree: worktree.Path, Branch: worktree.Branch, Base: worktree.Base})
	if err != nil {
		return orchd.WorktreeActed{}, err
	}
	return orchd.NewWorktreeActedLand(orchd.WorktreeActedLand{Action: orchd.WorktreeActedLandAction(worktreeActionLand), Strategy: orchd.WorktreeLanding(strategy)})
}

// removeEmptyWorktreeHere removes a closed agent's worktree when it holds no work; one that holds work
// stays for review. Discards on removal, because nothing is held and `git branch -d` would judge the
// branch against the root's HEAD, not its base. It answers "removed", "kept" or "none".
func removeEmptyWorktreeHere(ctx context.Context, db *store.Store, config types.WorktreeConfig, agent types.HereAgent, runner run.Runner) (string, error) {
	worktree, err := db.WorktreeOf(ctx, agent)
	if err != nil {
		return "", err
	}
	if worktree == nil {
		return "none", nil
	}
	held, err := worktrees.WorktreeHeldWork(ctx, worktree.Path, worktree.Base, runner)
	if err != nil {
		return "", err
	}
	if held != "" {
		return "kept", nil
	}
	provider, err := worktrees.WorktreeProvider(os.Getenv, worktree.Provider, config, worktrees.RunWorktreeCommand(ctx, runner))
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

// worktreeActedOn is an action taken on an agent's worktree on the host it is on. `Host` names a linked
// host; nil is this one.
type worktreeActedOn struct {
	Host  orchd.Optional[string]
	acted orchd.WorktreeActed
}

func actOnWorktree(ctx context.Context, state *server.DaemonState, key, action string, runner run.Runner) (worktreeActedOn, error) {
	settings, err := server.AgentSettings(ctx, state, types.AgentId(key))
	if err != nil {
		return worktreeActedOn{}, err
	}
	config := settings.Worktrees
	return atAgentHost(ctx, state, key, agentHostActs[worktreeActedOn]{
		Here: func(ctx context.Context, agent types.HereAgent) (worktreeActedOn, error) {
			acted, err := actOnWorktreeHere(ctx, state.Store.Get(), config, agent, action, runner)
			return worktreeActedOn{acted: acted}, err
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (worktreeActedOn, error) {
			acted, err := link.Deliver(ctx, hostLink, wire.PeerWorktreeCall(orchd.PeerWorktreeRequest{Key: key, Action: orchd.PeerWorktreeRequestAction(action)}), config.TimeoutMs)
			name := host.Name
			return worktreeActedOn{Host: orchd.Some(name), acted: acted}, err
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
	all, err := state.Presence.PresenceList(ctx)
	if err != nil {
		return wire.ReviewsResult{}, err
	}
	byID := shared.IndexPresenceByID(all)
	views, err := db.AgentViews(ctx)
	if err != nil {
		return wire.ReviewsResult{}, err
	}
	reviews, err := shared.CollectNonNil(views, func(view orchd.AgentView) (*orchd.ReviewItem, error) {
		return reviewOfAgent(ctx, state, db, runner, view, byID)
	})
	if err != nil {
		return wire.ReviewsResult{}, err
	}
	return wire.ReviewsResult{Reviews: reviews}, nil
}

// reviewOfAgent is the review item of one agent's branch, or nil when the agent is not finished, has no
// worktree here, or its branch is not ahead.
func reviewOfAgent(ctx context.Context, state *server.DaemonState, db *store.Store, runner run.Runner, view orchd.AgentView, byID map[string]orchd.PresenceEntry) (*orchd.ReviewItem, error) {
	settings, err := server.AgentSettings(ctx, state, types.AgentId(view.Id))
	if err != nil {
		return nil, err
	}
	worktree, err := worktreeHereOf(ctx, state.Here, db, view.Id)
	if err != nil {
		return nil, err
	}
	entry, hasEntry := byID[view.Id]
	// Closing a finished agent is the normal end of its turn; its branch still waits for review.
	done := hasEntry && entry.Status != nil && entry.Status.State == "done"
	if worktree == nil || view.HarnessId == "" || (!view.EndedAt.Set && !done) {
		return nil, nil
	}
	read, review, ok, err := readBranchReview(ctx, state, view.Id, runner)
	if err != nil || !ok || review.CommitsAhead == 0 {
		return nil, err
	}
	key := shared.AddressOf(view, byID)
	task, summary := reviewTaskAndSummary(entry, hasEntry, review.Summary)
	return &orchd.ReviewItem{
		Target:       reviewTarget(key, worktree.Branch, settings.Worktrees.BranchPrefix),
		Key:          key,
		Branch:       worktree.Branch,
		Worktree:     worktree.Path,
		Base:         worktree.Base,
		State:        orchd.ReviewItemStateDone,
		Task:         task,
		Summary:      summary,
		Diff:         review.Diff,
		CommitsAhead: review.CommitsAhead,
		Adapter:      view.HarnessId,
		Provider:     worktree.Provider,
		Ended:        view.EndedAt.Set,
		Host:         read.Host,
	}, nil
}

// worktreeHereOf is the worktree of an agent this host runs. A worktree is read where its agent runs;
// one on a linked host is not made yet, so it is nil.
func worktreeHereOf(ctx context.Context, thisHost hosts.Here, db *store.Store, id string) (*types.AgentWorktree, error) {
	here, err := processplace.HereAgentIfAny(ctx, thisHost, db, id)
	if err != nil || here == nil {
		return nil, err
	}
	return db.WorktreeOf(ctx, *here)
}

// readBranchReview reviews an agent's worktree. ok is false when the worktree cannot be read or the
// answer is not a review.
func readBranchReview(ctx context.Context, state *server.DaemonState, id string, runner run.Runner) (worktreeActedOn, orchd.WorktreeReview, bool, error) {
	read, err := actOnWorktree(ctx, state, id, worktreeActionReview, runner)
	if err != nil {
		state.Services.Logger.Debug("review.unreadable", orchlog.Text("key", id), orchlog.Text("error", err.Error()))
		return read, orchd.WorktreeReview{}, false, nil
	}
	variant, err := read.acted.Variant()
	if err != nil {
		return read, orchd.WorktreeReview{}, false, err
	}
	switch v := variant.(type) {
	case orchd.WorktreeActedReview:
		return read, v.Review, true, nil
	case orchd.WorktreeActedLand:
	case orchd.WorktreeActedRemove:
	}
	return read, orchd.WorktreeReview{}, false, nil
}

// reviewTaskAndSummary is an agent's task and the summary of its review: its collapsed result when it
// reported one, the branch's last subject otherwise.
func reviewTaskAndSummary(entry orchd.PresenceEntry, hasEntry bool, subject string) (string, string) {
	task := ""
	if hasEntry && entry.Status != nil && entry.Status.Task.Set {
		task = entry.Status.Task.Value
	}
	summary := subject
	if hasEntry && entry.Result.Set && entry.Result.Value != "" {
		if collapsed := util.Collapse(entry.Result.Value); collapsed != "" {
			summary = collapsed
		}
	}
	return task, summary
}

// AgentWorktree lands an agent's branch, or removes its worktree, where the worktree is.
func AgentWorktree(ctx context.Context, state *server.DaemonState, params wire.AgentWorktreeParams, runner run.Runner) (wire.AgentWorktreeResult, error) {
	acted, err := actOnWorktree(ctx, state, params.Key, string(params.Action), runner)
	return acted.acted, err
}

// PeerWorktreeHandler is the far side of actOnWorktree: only for an agent the asking host asked this
// one to run.
func PeerWorktreeHandler(state *server.DaemonState, runner run.Runner) func(ctx context.Context, params wire.PeerWorktreeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerWorktreeResult, error) {
	return func(ctx context.Context, params wire.PeerWorktreeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerWorktreeResult, error) {
		db := state.Store.Get()
		if _, err := requireOriginPeer(ctx, db, request, types.AgentId(params.Key)); err != nil {
			return wire.PeerWorktreeResult{}, err
		}
		settings, err := server.AgentSettings(ctx, state, types.AgentId(params.Key))
		if err != nil {
			return wire.PeerWorktreeResult{}, err
		}
		here, err := processplace.PlaceHere(ctx, state.Here, db, params.Key)
		if err != nil {
			return wire.PeerWorktreeResult{}, err
		}
		return actOnWorktreeHere(ctx, db, settings.Worktrees, here, string(params.Action), runner)
	}
}

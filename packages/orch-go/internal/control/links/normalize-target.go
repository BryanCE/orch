package links

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ErrTargetNotFound means a well-formed target names no agent.
var ErrTargetNotFound = errors.New("control target does not resolve to a presence identity")

// NormalizeControlTarget resolves any spelling of a target to the one canonical identity key.
func NormalizeControlTarget(ctx context.Context, thisHost hosts.Here, db *store.Store, book *presence.Book, target string) (string, error) {
	if js.Trim(target) == "" {
		encoded, _ := json.Marshal(target)
		return "", fmt.Errorf("control target must be a non-empty string: %s", encoded)
	}
	view, err := db.AgentView(ctx, types.AgentId(target))
	if err != nil {
		return "", err
	}
	if view != nil {
		return target, nil
	}
	views, err := db.AgentViews(ctx)
	if err != nil {
		return "", err
	}
	matches, err := matchingAgentViews(ctx, thisHost, db, target, views)
	if err != nil {
		return "", err
	}
	resolved, err := preferLiveAgentViews(ctx, book, matches)
	if err != nil {
		return "", err
	}
	keys := uniqueAgentViewIDs(resolved)
	if len(keys) == 1 {
		return keys[0], nil
	}
	if len(keys) > 1 {
		return "", fmt.Errorf("control target %s is ambiguous: %s", target, strings.Join(keys, ", "))
	}
	return "", fmt.Errorf("control target %s does not resolve to a presence identity: %w", target, ErrTargetNotFound)
}

// matchingAgentViews keeps the views the target names by agent name, or by handle when the handle's agent
// is here.
func matchingAgentViews(ctx context.Context, thisHost hosts.Here, db *store.Store, target string, views []orchd.AgentView) ([]orchd.AgentView, error) {
	matches := make([]orchd.AgentView, 0)
	for _, candidate := range views {
		handleMatches := candidate.Environment.Handle.Set && candidate.Environment.Handle.Value == target
		if candidate.Name != target && !handleMatches {
			continue
		}
		if candidate.Name != target && handleMatches {
			here, err := processplace.HereAgentIfAny(ctx, thisHost, db, candidate.Id)
			if err != nil {
				return nil, err
			}
			if here == nil {
				continue
			}
		}
		matches = append(matches, candidate)
	}
	return matches, nil
}

// preferLiveAgentViews keeps the matches with a live presence, or every match when none is live.
func preferLiveAgentViews(ctx context.Context, book *presence.Book, matches []orchd.AgentView) ([]orchd.AgentView, error) {
	presenceByAgent, err := book.LoadPresence(ctx)
	if err != nil {
		return nil, err
	}
	live := make([]orchd.AgentView, 0, len(matches))
	for _, candidate := range matches {
		entry, ok := presenceByAgent[candidate.Id]
		if ok && types.NotDead(&entry) {
			live = append(live, candidate)
		}
	}
	if len(live) > 0 {
		return live, nil
	}
	return matches, nil
}

// uniqueAgentViewIDs returns the agent ids of the views, each id once, in order.
func uniqueAgentViewIDs(views []orchd.AgentView) []string {
	keys := make([]string, 0, len(views))
	seen := make(map[string]struct{}, len(views))
	for _, candidate := range views {
		if _, ok := seen[candidate.Id]; !ok {
			seen[candidate.Id] = struct{}{}
			keys = append(keys, candidate.Id)
		}
	}
	return keys
}

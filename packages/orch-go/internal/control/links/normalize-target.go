package links

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NormalizeControlTarget resolves any spelling of a target to the one canonical identity key.
func NormalizeControlTarget(ctx context.Context, db *store.Store, book *presence.Book, target string) (string, error) {
	if js.Trim(target) == "" {
		encoded, _ := json.Marshal(target)
		return "", fmt.Errorf("control target must be a non-empty string: %s", encoded)
	}
	view, err := db.AgentView(ctx, target)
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
	matches := make([]orchd.AgentView, 0)
	for _, candidate := range views {
		handleMatches := candidate.Environment.Handle.Set && candidate.Environment.Handle.Value == target
		if candidate.Name != target && !handleMatches {
			continue
		}
		if candidate.Name != target && handleMatches {
			here, err := processplace.HereAgentIfAny(ctx, db, candidate.Id)
			if err != nil {
				return "", err
			}
			if here == nil {
				continue
			}
		}
		matches = append(matches, candidate)
	}
	presenceByAgent, err := book.LoadPresence(ctx)
	if err != nil {
		return "", err
	}
	live := make([]orchd.AgentView, 0, len(matches))
	for _, candidate := range matches {
		entry, ok := presenceByAgent[candidate.Id]
		if ok && types.NotDead(&entry) {
			live = append(live, candidate)
		}
	}
	resolved := matches
	if len(live) > 0 {
		resolved = live
	}
	keys := make([]string, 0, len(resolved))
	seen := make(map[string]struct{}, len(resolved))
	for _, candidate := range resolved {
		if _, ok := seen[candidate.Id]; !ok {
			seen[candidate.Id] = struct{}{}
			keys = append(keys, candidate.Id)
		}
	}
	if len(keys) == 1 {
		return keys[0], nil
	}
	if len(keys) > 1 {
		return "", fmt.Errorf("control target %s is ambiguous: %s", target, strings.Join(keys, ", "))
	}
	return "", fmt.Errorf("control target %s does not resolve to a presence identity", target)
}

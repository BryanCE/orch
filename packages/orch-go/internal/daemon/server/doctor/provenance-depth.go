package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CheckProvenanceDepth reports live agents whose provenance depth exceeds the configured fleet limit.
func CheckProvenanceDepth(ctx context.Context, s *store.Store, settings *types.OrchSettings) (types.CheckResult, error) {
	if settings == nil {
		return types.CheckResult{ID: "provenance-depth", Label: "Provenance depth", Status: types.CheckStatusSkip, Detail: "no settings.json; fleet.max_depth is not configured"}, nil
	}
	rows, err := s.LiveAgents(ctx)
	if err != nil {
		return types.CheckResult{}, err
	}
	lookup := make(map[string]policy.ProvenanceNode, len(rows))
	for _, row := range rows {
		lookup[row.ID] = policy.ProvenanceNode{SpawnedBy: row.SpawnedBy}
	}
	violations := make([]string, 0)
	for _, row := range rows {
		depth := policy.DepthOf(lookup, row.ID)
		if int64(depth) > settings.Fleet.MaxDepth {
			violations = append(violations, fmt.Sprintf("%s is at depth %d; fleet.max_depth (%d)", row.Name, depth, settings.Fleet.MaxDepth))
		}
	}
	if len(violations) == 0 {
		return types.CheckResult{ID: "provenance-depth", Label: "Provenance depth", Status: types.CheckStatusOk, Detail: "no agents exceed fleet.max_depth"}, nil
	}
	return types.CheckResult{ID: "provenance-depth", Label: "Provenance depth", Status: types.CheckStatusWarn, Detail: strings.Join(violations, "\n    ")}, nil
}

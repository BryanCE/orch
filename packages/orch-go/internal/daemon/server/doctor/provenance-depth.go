package doctor

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// checkProvenanceDepth reports live agents whose provenance depth exceeds the configured fleet limit.
func checkProvenanceDepth(ctx context.Context, s *store.Store, settings *types.OrchSettings) (types.CheckResult, error) {
	c := check{"provenance-depth", "Provenance depth"}
	return c.overLiveAgents(ctx, s, settings, "no settings.json; fleet.max_depth is not configured", "no agents exceed fleet.max_depth", func(rows []types.AgentRow) []string {
		lookup := make(map[string]policy.ProvenanceNode, len(rows))
		for _, row := range rows {
			lookup[string(row.ID)] = policy.ProvenanceNode{SpawnedBy: row.SpawnedBy}
		}
		violations := make([]string, 0)
		for _, row := range rows {
			depth := policy.DepthOf(lookup, string(row.ID))
			if int64(depth) > settings.Fleet.MaxDepth {
				violations = append(violations, fmt.Sprintf("%s is at depth %d; fleet.max_depth (%d)", row.Name, depth, settings.Fleet.MaxDepth))
			}
		}
		return violations
	})
}

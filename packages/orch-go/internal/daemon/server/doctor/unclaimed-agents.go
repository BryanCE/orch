package doctor

import (
	"context"
	"fmt"
	"math"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// checkUnclaimedAgents reports live agents that have remained unclaimed past the configured threshold.
func checkUnclaimedAgents(ctx context.Context, s *store.Store, settings *types.OrchSettings, now float64) (types.CheckResult, error) {
	c := check{"unclaimed-agents", "Unclaimed agents"}
	return c.overLiveAgents(ctx, s, settings, "no settings.json; doctor.unclaimed_after_ms is not configured", "no live agents remain unclaimed past doctor.unclaimed_after_ms", func(rows []types.AgentRow) []string {
		violations := make([]string, 0)
		for _, agent := range rows {
			if agent.ClaimedAt == nil && now-agent.CreatedAt > float64(settings.Doctor.UnclaimedAfterMS) {
				minutes := math.Floor((now - agent.CreatedAt) / float64(units.MSPerMinute))
				violations = append(violations, fmt.Sprintf("%s spawned %.0f min ago, never claimed", agent.Name, minutes))
			}
		}
		return violations
	})
}

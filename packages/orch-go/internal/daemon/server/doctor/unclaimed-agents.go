package doctor

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// CheckUnclaimedAgents reports live agents that have remained unclaimed past the configured threshold.
func CheckUnclaimedAgents(ctx context.Context, s *store.Store, settings *types.OrchSettings, now float64) (types.CheckResult, error) {
	if settings == nil {
		return types.CheckResult{ID: "unclaimed-agents", Label: "Unclaimed agents", Status: types.CheckStatusSkip, Detail: "no settings.json; doctor.unclaimed_after_ms is not configured"}, nil
	}
	rows, err := s.LiveAgents(ctx)
	if err != nil {
		return types.CheckResult{}, err
	}
	violations := make([]string, 0)
	for _, agent := range rows {
		if agent.ClaimedAt == nil && now-agent.CreatedAt > float64(settings.Doctor.UnclaimedAfterMS) {
			minutes := math.Floor((now - agent.CreatedAt) / float64(units.MSPerMinute))
			violations = append(violations, fmt.Sprintf("%s spawned %.0f min ago, never claimed", agent.Name, minutes))
		}
	}
	if len(violations) == 0 {
		return types.CheckResult{ID: "unclaimed-agents", Label: "Unclaimed agents", Status: types.CheckStatusOk, Detail: "no live agents remain unclaimed past doctor.unclaimed_after_ms"}, nil
	}
	return types.CheckResult{ID: "unclaimed-agents", Label: "Unclaimed agents", Status: types.CheckStatusWarn, Detail: strings.Join(violations, "\n    ")}, nil
}

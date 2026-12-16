package doctor

import (
	"context"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// check names one doctor check.
type check struct{ id, label string }

// skip is the check skipped, for detail.
func (c check) skip(detail string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: c.id, Label: c.label, Status: types.CheckStatusSkip, Detail: detail}}
}

// fail is the check failure, for detail.
func (c check) fail(detail string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: c.id, Label: c.label, Status: types.CheckStatusFail, Detail: detail}}
}

// overLiveAgents skips without settings and otherwise evaluates findings over every live agent.
func (c check) overLiveAgents(ctx context.Context, s *store.Store, settings *types.OrchSettings, unset, okDetail string, findings func(rows []types.AgentRow) []string) (types.CheckResult, error) {
	if settings == nil {
		return c.skip(unset), nil
	}
	rows, err := s.LiveAgents(ctx)
	if err != nil {
		return types.CheckResult{}, err
	}
	return c.verdict(findings(rows), okDetail), nil
}

// warn is the check warning, for detail.
func (c check) warn(detail string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: c.id, Label: c.label, Status: types.CheckStatusWarn, Detail: detail}}
}

// verdict is ok with okDetail when findings is empty, else warn with the findings joined by "\n    ".
func (c check) verdict(findings []string, okDetail string) types.CheckResult {
	if len(findings) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: c.id, Label: c.label, Status: types.CheckStatusOk, Detail: okDetail}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: c.id, Label: c.label, Status: types.CheckStatusWarn, Detail: strings.Join(findings, "\n    ")}}
}

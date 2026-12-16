package settings

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// automaticRepair is what an automatic repair will change, one line per key.
type automaticRepair struct {
	Changes []string
	Apply   func() error
}

// ViewDefectOf is a defect as the repair screen shows it. An expected value of null is no expected value.
func ViewDefectOf(defect types.SettingsDefect) ViewDefect {
	view := ViewDefect{Path: defect.Path, Value: defect.Value, Problem: defect.Problem, Suggestion: defect.Suggestion}
	if expected, err := schema.Decode(defect.Expected); err == nil && expected.Kind != schema.Null {
		view.Expected = expected
	}
	return view
}

// AutomaticSettingsRepair brings a settings.json this build cannot read forward to the current shape, keeping every key it can still read. Nil when the file reads clean, or holds a defect no repair can fix (bad JSON), which only a person or a full re-record can mend.
func AutomaticSettingsRepair(ctx context.Context, reg *Registry, manager types.SettingsManager) (*automaticRepair, error) {
	defects, err := SettingsDefects(reg, string(manager.File()))
	if err != nil {
		return nil, err
	}
	if len(defects) == 0 {
		return nil, nil
	}
	state := automaticRepairState(defects)
	if state == nil {
		return nil, nil
	}
	repairs, err := PlannedRepairs(*state)
	if err != nil {
		return nil, err
	}
	changes := make([]string, len(state.Defects))
	for index, defect := range state.Defects {
		choice := types.RepairChoiceLeave
		if index < len(state.Choices) {
			choice = state.Choices[index]
		}
		changes[index] = defect.Path + ": " + repairActionLabel(ViewDefectOf(defect), choice)
	}
	return &automaticRepair{
		Changes: changes,
		Apply: func() error {
			return ApplySettingsRepairs(reg, ctx, manager, repairs)
		},
	}, nil
}

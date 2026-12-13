package settings

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AutomaticSettingsRepair is what an automatic repair will change, one line per key; nil when nothing needs it.
type AutomaticSettingsRepair struct {
	Changes []string
	Apply   func() error
}

func viewDefectForRepair(defect types.SettingsDefect) ViewDefect {
	var expected any
	if len(defect.Expected) != 0 {
		_ = json.Unmarshal(defect.Expected, &expected)
	}
	return ViewDefect{
		Path:       defect.Path,
		Value:      defect.Value,
		Problem:    defect.Problem,
		Suggestion: defect.Suggestion,
		Expected:   expected,
	}
}

// AutomaticSettingsRepair brings a settings.json this build cannot read forward to the current shape, keeping every key it can still read. Nil when the file reads clean, or holds a defect no repair can fix (bad JSON), which only a person or a full re-record can mend.
func AutomaticSettingsRepair(manager types.SettingsManager) *AutomaticSettingsRepair {
	defects := SettingsDefects(string(manager.File()))
	if len(defects) == 0 {
		return nil
	}
	state := AutomaticRepairState(defects)
	if state == nil {
		return nil
	}
	repairs := PlannedRepairs(*state)
	changes := make([]string, len(state.Defects))
	for index, defect := range state.Defects {
		choice := types.RepairChoiceLeave
		if index < len(state.Choices) {
			choice = state.Choices[index]
		}
		changes[index] = defect.Path + ": " + RepairActionLabel(viewDefectForRepair(defect), choice)
	}
	return &AutomaticSettingsRepair{
		Changes: changes,
		Apply: func() error {
			return ApplySettingsRepairs(context.Background(), manager, repairs)
		},
	}
}

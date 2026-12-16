package settings

import (
	"fmt"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RepairChoicesFor returns the choices that are meaningful for one settings defect.
func RepairChoicesFor(defect types.SettingsDefect) []types.RepairChoice {
	choices := []types.RepairChoice{}
	if defect.Suggestion.Set {
		choices = append(choices, types.RepairChoiceRename)
	}
	if defect.Expected != nil {
		choices = append(choices, types.RepairChoiceSet)
	}
	if defect.Path != "" {
		choices = append(choices, types.RepairChoiceDrop)
	}
	return append(choices, types.RepairChoiceLeave)
}

// CreateRepairState creates a repair screen state with every defect initially left untouched.
func CreateRepairState(defects []types.SettingsDefect) types.RepairState {
	choices := make([]types.RepairChoice, len(defects))
	for i := range choices {
		choices[i] = types.RepairChoiceLeave
	}
	return types.RepairState{Defects: defects, Choices: choices, FocusedIndex: 0}
}

// AutomaticRepairState sets every defect to its first meaningful choice: rename a typo, set a pinned
// value, else drop the key so its default applies. Nil when a defect has no fix but leaving it (bad JSON).
func AutomaticRepairState(defects []types.SettingsDefect) *types.RepairState {
	choices := make([]types.RepairChoice, 0, len(defects))
	for _, defect := range defects {
		choices = append(choices, RepairChoicesFor(defect)[0])
	}
	if slices.Contains(choices, types.RepairChoiceLeave) {
		return nil
	}
	return &types.RepairState{Defects: defects, Choices: choices, FocusedIndex: 0}
}

// RepairReducer applies one repair-screen action without mutating the existing state.
func RepairReducer(state types.RepairState, action types.RepairAction) (types.RepairState, error) {
	if len(state.Defects) == 0 {
		return state, nil
	}
	switch action.Type {
	case types.RepairActionMove:
		delta := -1
		if action.Direction == types.MoveDirectionDown {
			delta = 1
		}
		state.FocusedIndex = max(0, min(len(state.Defects)-1, state.FocusedIndex+delta))
		state.Reason = ""
		return state, nil
	case types.RepairActionChoose:
		if state.FocusedIndex < 0 || state.FocusedIndex >= len(state.Defects) {
			return state, nil
		}
		defect := state.Defects[state.FocusedIndex]
		if !slices.Contains(RepairChoicesFor(defect), action.Choice) {
			state.Reason = refusedChoiceReason(defect, action.Choice)
			return state, nil
		}
		choices := make([]types.RepairChoice, len(state.Choices))
		copy(choices, state.Choices)
		if state.FocusedIndex < len(choices) {
			choices[state.FocusedIndex] = action.Choice
		}
		state.Choices = choices
		state.Reason = ""
		return state, nil
	default:
		return types.RepairState{}, fmt.Errorf("unknown repair action %q", action.Type)
	}
}

// refusedChoiceReason says why a defect cannot take a choice.
func refusedChoiceReason(defect types.SettingsDefect, choice types.RepairChoice) string {
	label := defect.Path
	if defect.Path == "" {
		label = "The settings file"
	}
	switch choice {
	case types.RepairChoiceRename:
		return label + " has no suggested key to rename to"
	case types.RepairChoiceSet:
		return label + " has no expected value to set"
	case types.RepairChoiceDrop:
		return label + " cannot be dropped"
	case types.RepairChoiceLeave:
		return label + " cannot refuse leaving the defect"
	default:
		return string(choice)
	}
}

// PlannedRepairs converts the choices in state into the edits a caller may apply.
func PlannedRepairs(state types.RepairState) ([]types.SettingsRepair, error) {
	repairs := []types.SettingsRepair{}
	for index, defect := range state.Defects {
		if index >= len(state.Choices) {
			continue
		}
		path := defect.Path
		switch state.Choices[index] {
		case types.RepairChoiceLeave:
			continue
		case types.RepairChoiceRename:
			if defect.Suggestion.Set {
				repairs = append(repairs, types.SettingsRepair{Kind: types.SettingsRepairRename, From: orchd.Some(path), To: defect.Suggestion})
			}
		case types.RepairChoiceSet:
			if defect.Expected != nil {
				repairs = append(repairs, types.SettingsRepair{Kind: types.SettingsRepairSet, Path: orchd.Some(path), Value: defect.Expected})
			}
		case types.RepairChoiceDrop:
			repairs = append(repairs, types.SettingsRepair{Kind: types.SettingsRepairDrop, Path: orchd.Some(path)})
		default:
			return nil, fmt.Errorf("unknown repair choice %q", state.Choices[index])
		}
	}
	return repairs, nil
}

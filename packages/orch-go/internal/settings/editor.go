package settings

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CreateEditorState creates a browsing editor over a grouped, ordered copy of the declarations.
func CreateEditorState(settings []types.EditorSetting) types.BrowsingState {
	ordered := append([]types.EditorSetting{}, settings...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Spec.Group == ordered[j].Spec.Group {
			return ordered[i].Spec.Key < ordered[j].Spec.Key
		}
		return ordered[i].Spec.Group < ordered[j].Spec.Group
	})
	return types.BrowsingState{Mode: "browsing", Settings: ordered, FocusedIndex: 0, PendingWrites: []types.PendingWrite{}}
}

// EditorReducer applies an editor action and returns its next state.
func EditorReducer(state types.EditorState, action types.EditorAction) types.EditorState {
	switch action.Type {
	case "move":
		if state.Mode != "browsing" || len(state.Settings) == 0 {
			return state
		}
		delta := int64(-1)
		if action.Direction == "down" {
			delta = 1
		}
		next := state.FocusedIndex + delta
		if next < 0 {
			next = 0
		} else if next >= int64(len(state.Settings)) {
			next = int64(len(state.Settings) - 1)
		}
		state.FocusedIndex = next
		state.Reason = nil
		return state
	case "open":
		if state.Mode != "browsing" {
			return state
		}
		if state.FocusedIndex < 0 || state.FocusedIndex >= int64(len(state.Settings)) {
			state.Reason = stringPointer("No settings available")
			return state
		}
		focused := state.Settings[state.FocusedIndex]
		if focused.Spec.Write == nil {
			state.Reason = stringPointer(focused.Spec.Key + " is read-only")
			return state
		}
		return types.EditorState{Mode: "editing", Settings: state.Settings, FocusedIndex: state.FocusedIndex, Focused: &focused, Draft: focused.Value, PendingWrites: state.PendingWrites}
	case "cancel":
		if state.Mode != "editing" {
			return state
		}
		return types.EditorState{Mode: "browsing", Settings: state.Settings, FocusedIndex: state.FocusedIndex, PendingWrites: state.PendingWrites}
	case "commit":
		if state.Mode != "editing" || state.Focused == nil {
			return state
		}
		if reason := validateEditorValue(state.Focused.Spec.Type, action.Value); reason != "" {
			state.Reason = stringPointer(reason)
			return state
		}
		updated := *state.Focused
		updated.Value = action.Value
		settings := append([]types.EditorSetting(nil), state.Settings...)
		if state.FocusedIndex >= 0 && state.FocusedIndex < int64(len(settings)) {
			settings[state.FocusedIndex] = updated
		}
		writes := append([]types.PendingWrite(nil), state.PendingWrites...)
		nextWrite := types.PendingWrite{Key: state.Focused.Spec.Key, Value: action.Value}
		found := false
		for i := range writes {
			if writes[i].Key == nextWrite.Key {
				writes[i] = nextWrite
				found = true
				break
			}
		}
		if !found {
			writes = append(writes, nextWrite)
		}
		return types.EditorState{Mode: "browsing", Settings: settings, FocusedIndex: state.FocusedIndex, PendingWrites: writes}
	default:
		return state
	}
}

func stringPointer(value string) *string { return &value }

func validateEditorValue(kind types.SettingKind, value any) string {
	switch kind.Kind {
	case types.SettingKindBoolean:
		if _, ok := value.(bool); !ok {
			return "Value must be a boolean"
		}
	case types.SettingKindNumber:
		if kind.None != nil && *kind.None && value == nil {
			return ""
		}
		number, ok := value.(float64)
		if !ok || math.IsNaN(number) || math.IsInf(number, 0) || (kind.Whole != nil && *kind.Whole && math.Trunc(number) != number) {
			noun := "a number"
			if kind.Whole != nil && *kind.Whole {
				noun = "an integer"
			}
			if kind.None != nil && *kind.None {
				noun += " or none"
			}
			return "Value must be " + noun
		}
		if kind.Min != nil && number < *kind.Min {
			return fmt.Sprintf("Value must be at least %v", *kind.Min)
		}
		if kind.Max != nil && number > *kind.Max {
			return fmt.Sprintf("Value must be at most %v", *kind.Max)
		}
	case types.SettingKindChoice:
		if text, ok := value.(string); !ok || !contains(kind.Choices, text) {
			return "Value must be one of: " + strings.Join(kind.Choices, ", ")
		}
	case types.SettingKindText, types.SettingKindPrompt, types.SettingKindSigner:
		if _, ok := value.(string); !ok {
			return "Value must be text"
		}
	case types.SettingKindMulti:
		values, ok := value.([]any)
		if !ok {
			return "Value must be a list of strings"
		}
		for _, item := range values {
			text, ok := item.(string)
			if !ok {
				return "Value must be a list of strings"
			}
			if !contains(kind.Choices, text) {
				return "Values must be chosen from: " + strings.Join(kind.Choices, ", ")
			}
		}
	case types.SettingKindSinks:
		values, ok := value.([]any)
		if !ok {
			return "Value must be a list of sinks"
		}
		for _, item := range values {
			entry, ok := item.(map[string]any)
			if !ok {
				return "Sinks must be chosen from: " + strings.Join(kind.Choices, ", ")
			}
			id, ok := entry["id"].(string)
			if !ok || !contains(kind.Choices, id) {
				return "Sinks must be chosen from: " + strings.Join(kind.Choices, ", ")
			}
		}
	case types.SettingKindModels, types.SettingKindCompaction, types.SettingKindLineup, types.SettingKindList:
		if value == nil {
			return "Value must be a JSON array or object"
		}
		if _, ok := value.(map[string]any); !ok {
			if _, ok := value.([]any); !ok {
				return "Value must be a JSON array or object"
			}
		}
	}
	return ""
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

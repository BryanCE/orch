package settings

import (
	"math"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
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
		return moveFocus(state, action.Direction)
	case "open":
		return openFocused(state)
	case "cancel":
		if state.Mode != "editing" {
			return state
		}
		return types.EditorState{Mode: "browsing", Settings: state.Settings, FocusedIndex: state.FocusedIndex, PendingWrites: state.PendingWrites}
	case "commit":
		return commitDraft(state, action.Value)
	default:
		return state
	}
}

// moveFocus moves the browsing focus one setting up or down, stopping at either end.
func moveFocus(state types.EditorState, direction string) types.EditorState {
	if state.Mode != "browsing" || len(state.Settings) == 0 {
		return state
	}
	delta := int64(-1)
	if direction == "down" {
		delta = 1
	}
	state.FocusedIndex = min(max(state.FocusedIndex+delta, 0), int64(len(state.Settings)-1))
	state.Reason = orchd.Optional[string]{}
	return state
}

// openFocused starts editing the focused setting, or says why it cannot.
func openFocused(state types.EditorState) types.EditorState {
	if state.Mode != "browsing" {
		return state
	}
	if state.FocusedIndex < 0 || state.FocusedIndex >= int64(len(state.Settings)) {
		state.Reason = orchd.Some("No settings available")
		return state
	}
	focused := state.Settings[state.FocusedIndex]
	if focused.Spec.Write == nil {
		state.Reason = orchd.Some(focused.Spec.Key + " is read-only")
		return state
	}
	return types.EditorState{Mode: "editing", Settings: state.Settings, FocusedIndex: state.FocusedIndex, Focused: &focused, Draft: focused.Value, PendingWrites: state.PendingWrites}
}

// commitDraft takes the edited value into the settings and the pending writes, and goes back to
// browsing; a value the kind refuses keeps editing with the reason.
func commitDraft(state types.EditorState, raw []byte) types.EditorState {
	if state.Mode != "editing" || state.Focused == nil {
		return state
	}
	committed, reason := committedValue(state.Focused.Spec.Type, raw)
	if reason != "" {
		state.Reason = orchd.Some(reason)
		return state
	}
	updated := *state.Focused
	updated.Value = committed
	settings := append([]types.EditorSetting(nil), state.Settings...)
	if state.FocusedIndex >= 0 && state.FocusedIndex < int64(len(settings)) {
		settings[state.FocusedIndex] = updated
	}
	writes := withPendingWrite(state.PendingWrites, types.PendingWrite{Key: state.Focused.Spec.Key, Value: committed})
	return types.EditorState{Mode: "browsing", Settings: settings, FocusedIndex: state.FocusedIndex, PendingWrites: writes}
}

// withPendingWrite is a copy of writes with next replacing the write to the same key, or added.
func withPendingWrite(writes []types.PendingWrite, next types.PendingWrite) []types.PendingWrite {
	copied := append([]types.PendingWrite(nil), writes...)
	for i := range copied {
		if copied[i].Key == next.Key {
			copied[i] = next
			return copied
		}
	}
	return append(copied, next)
}

// committedValue reads the JSON an action commits as a value of the kind, or says why the kind refuses it.
func committedValue(kind types.SettingKind, raw []byte) (types.SettingValue, string) {
	value, err := types.DecodeSettingValue(kind.Kind, raw)
	if err != nil {
		return nil, refusalOf(kind)
	}
	if reason := refusalOfValue(kind, value); reason != "" {
		return nil, reason
	}
	return value, ""
}

// refusalOf is what a kind says of a value that is not of its kind.
func refusalOf(kind types.SettingKind) string {
	switch kind.Kind {
	case types.SettingKindBoolean:
		return "Value must be a boolean"
	case types.SettingKindNumber:
		return numberRefusal(kind)
	case types.SettingKindChoice:
		return "Value must be one of: " + strings.Join(kind.Choices, ", ")
	case types.SettingKindText, types.SettingKindPrompt, types.SettingKindSigner:
		return "Value must be text"
	case types.SettingKindMulti:
		return "Value must be a list of strings"
	case types.SettingKindSinks:
		return "Value must be a list of sinks"
	case types.SettingKindModels, types.SettingKindCompaction, types.SettingKindLineup, types.SettingKindList:
		return "Value must be a JSON array or object"
	}
	return "Value must be a JSON array or object"
}

func numberRefusal(kind types.SettingKind) string {
	noun := "a number"
	if kind.Whole.Set && kind.Whole.Value {
		noun = "an integer"
	}
	if kind.None.Set && kind.None.Value {
		noun += " or none"
	}
	return "Value must be " + noun
}

// refusalOfValue is why a value of the kind's own type is still refused, empty when it is taken.
func refusalOfValue(kind types.SettingKind, value types.SettingValue) string {
	switch held := value.(type) {
	case types.UnsetValue:
		return refusalOfUnset(kind)
	case types.NumberValue:
		return refusalOfNumber(kind, float64(held))
	case types.ChoiceValue:
		if !contains(kind.Choices, string(held)) {
			return refusalOf(kind)
		}
	case types.MultiValue:
		return refusalOfMulti(kind, held)
	case types.SinksValue:
		return refusalOfSinks(kind, held)
	case types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
		return refusalOfShape(kind, held)
	case types.BooleanValue, types.PromptValue, types.SignerValue, types.TextValue:
	}
	return ""
}

func refusalOfUnset(kind types.SettingKind) string {
	if kind.Kind == types.SettingKindNumber && kind.None.Set && kind.None.Value {
		return ""
	}
	return refusalOf(kind)
}

func refusalOfNumber(kind types.SettingKind, number float64) string {
	if math.IsNaN(number) || math.IsInf(number, 0) || (kind.Whole.Set && kind.Whole.Value && math.Trunc(number) != number) {
		return numberRefusal(kind)
	}
	if kind.Min.Set && number < kind.Min.Value {
		return "Value must be at least " + js.Number(kind.Min.Value)
	}
	if kind.Max.Set && number > kind.Max.Value {
		return "Value must be at most " + js.Number(kind.Max.Value)
	}
	return ""
}

func refusalOfMulti(kind types.SettingKind, values types.MultiValue) string {
	for _, text := range values {
		if !contains(kind.Choices, text) {
			return "Values must be chosen from: " + strings.Join(kind.Choices, ", ")
		}
	}
	return ""
}

func refusalOfSinks(kind types.SettingKind, sinks types.SinksValue) string {
	if sinks.Tree.Kind != schema.Array {
		return refusalOf(kind)
	}
	for _, entry := range sinks.Tree.Items {
		if id := entry.Get("id"); entry.Kind != schema.Object || id == nil || id.Kind != schema.String || !contains(kind.Choices, id.Str) {
			return "Sinks must be chosen from: " + strings.Join(kind.Choices, ", ")
		}
	}
	return ""
}

func refusalOfShape(kind types.SettingKind, value types.SettingValue) string {
	tree, err := types.SettingValueTree(value)
	if err != nil || (tree.Kind != schema.Object && tree.Kind != schema.Array) {
		return refusalOf(kind)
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

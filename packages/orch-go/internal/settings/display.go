package settings

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SourceLabels names the place a settings value comes from.
var SourceLabels = map[types.SettingSource]string{
	types.SettingSourceFlag:    "flag",
	types.SettingSourceProject: "local",
	types.SettingSourceGlobal:  "global",
	types.SettingSourceDefault: "default",
}

// LayerLabel says what a manager calls the file it writes.
func LayerLabel(manager types.SettingsManager) string {
	if manager.Scope().Kind() == types.SettingsScopeKindProject {
		return SourceLabels[types.SettingSourceProject]
	}
	return SourceLabels[types.SettingSourceGlobal]
}

// DisplayTree shows a JSON value on one line: scalars bare, shapes as JSON, null or nothing as "(none)".
func DisplayTree(tree *schema.Value) string {
	if tree == nil {
		return "(none)"
	}
	switch tree.Kind {
	case schema.Null:
		return "(none)"
	case schema.String:
		return tree.Str
	case schema.Bool:
		return fmt.Sprint(tree.Bool)
	case schema.Number:
		return js.Number(tree.Num)
	case schema.Array, schema.Object:
		return string(schema.Encode(tree))
	}
	return string(schema.Encode(tree))
}

// DisplaySetting shows a settings value as its declared kind shows it.
func DisplaySetting(value types.SettingValue, kind types.SettingKind) string {
	switch held := value.(type) {
	case types.SinksValue:
		if held.Tree.Kind == schema.Array {
			return displaySinks(held.Tree, kind)
		}
	case types.BooleanValue:
		return fmt.Sprint(bool(held))
	case types.NumberValue:
		return js.Number(float64(held))
	case types.ChoiceValue, types.CompactionValue, types.LineupValue, types.ListValue, types.ModelsValue, types.MultiValue, types.PromptValue, types.SignerValue, types.TextValue, types.UnsetValue:
	}
	tree, err := types.SettingValueTree(value)
	if err != nil {
		return "(none)"
	}
	return DisplayTree(tree)
}

func displaySinks(entries *schema.Value, kind types.SettingKind) string {
	if len(entries.Items) == 0 {
		return "(none)"
	}
	shown := make([]string, 0, len(entries.Items))
	for _, entry := range entries.Items {
		shown = append(shown, displaySink(entry, kind))
	}
	return strings.Join(shown, "; ")
}

func displaySink(row *schema.Value, kind types.SettingKind) string {
	id := row.Get("id")
	if row.Kind != schema.Object || id == nil || id.Kind != schema.String {
		return DisplayTree(row)
	}
	field, exists := kind.Fields[id.Str]
	result := id.Str
	if carried := row.Get(field.Name); exists && carried != nil {
		result += "=" + DisplayTree(carried)
	}
	states := row.Get("on")
	if states == nil || states.Kind != schema.Array {
		return result + " on " + strings.Join(kind.DefaultStates, ",")
	}
	labels := make([]string, 0, len(states.Items))
	for _, state := range states.Items {
		labels = append(labels, schema.StringOf(state))
	}
	return result + " on " + strings.Join(labels, ",")
}

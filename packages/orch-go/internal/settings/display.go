package settings

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SourceLabels names the place a settings value comes from.
var SourceLabels = map[types.SettingSource]string{
	types.SettingSourceFlag:    "flag",
	types.SettingSourceProject: "local",
	types.SettingSourceInstall: "global",
	types.SettingSourceDefault: "default",
}

// LayerLabel says what a manager calls the file it writes.
func LayerLabel(manager types.SettingsManager) string {
	if manager.Scope().Kind() == types.SettingsScopeKindProject {
		return SourceLabels[types.SettingSourceProject]
	}
	return SourceLabels[types.SettingSourceInstall]
}

// DisplayValue shows a settings value on one line: scalars bare, shapes as JSON, null or nothing as "(none)".
func DisplayValue(value any) string {
	if value == nil {
		return "(none)"
	}
	switch item := value.(type) {
	case string:
		return item
	case bool:
		return fmt.Sprint(item)
	case float64:
		return fmt.Sprint(item)
	case float32:
		return fmt.Sprint(item)
	case int:
		return fmt.Sprint(item)
	case int64:
		return fmt.Sprint(item)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return "(none)"
		}
		return string(encoded)
	}
}

// DisplaySetting shows a settings value as its declared kind shows it.
func DisplaySetting(value any, kind types.SettingKind) string {
	entries, ok := value.([]any)
	if kind.Kind != types.SettingKindSinks || !ok {
		return DisplayValue(value)
	}
	if len(entries) == 0 {
		return "(none)"
	}
	shown := make([]string, 0, len(entries))
	for _, entry := range entries {
		shown = append(shown, displaySink(entry, kind))
	}
	return strings.Join(shown, "; ")
}

func displaySink(entry any, kind types.SettingKind) string {
	row, ok := entry.(map[string]any)
	if !ok {
		return DisplayValue(entry)
	}
	id, ok := row["id"].(string)
	if !ok {
		return DisplayValue(entry)
	}
	field, exists := kind.Fields[id]
	carried, carries := row[field.Name]
	result := id
	if exists && carries {
		result += "=" + DisplayValue(carried)
	}
	states, ok := row["on"].([]any)
	if !ok {
		result += " on " + strings.Join(kind.DefaultStates, ",")
		return result
	}
	labels := make([]string, 0, len(states))
	for _, state := range states {
		labels = append(labels, fmt.Sprint(state))
	}
	return result + " on " + strings.Join(labels, ",")
}

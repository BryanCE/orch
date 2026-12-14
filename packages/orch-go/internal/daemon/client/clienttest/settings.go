package clienttest

import (
	"fmt"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DefaultSettings is a settings manager that touches no file, reported as dir's settings.json. Its text is the
// current schema version, a runtime, and every other setting at its default: the text settingsFixtureText({}) gives
// in TypeScript.
func DefaultSettings(dir string) types.SettingsManager {
	text := fmt.Sprintf("{\n  \"schemaVersion\": %d,\n  \"runtime\": \"node\"\n}\n", settings.SETTINGS_SCHEMA)
	return settings.InMemorySettingsManager(&text, settings.ReportedSettingsPath(filepath.Join(dir, "settings.json")))
}

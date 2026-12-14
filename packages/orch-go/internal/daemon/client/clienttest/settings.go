package clienttest

import (
	"fmt"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DefaultSettingsText is the settings text a test starts from: the current schema version, a runtime, and every
// other setting at its default. It is the text settingsFixtureText({}) gives in TypeScript.
func DefaultSettingsText() string {
	return fmt.Sprintf("{\n  \"schemaVersion\": %d,\n  \"runtime\": \"node\"\n}\n", settings.SETTINGS_SCHEMA)
}

// DefaultSettings is a settings manager over DefaultSettingsText that touches no file, reported as dir's settings.json.
func DefaultSettings(dir string) types.SettingsManager {
	text := DefaultSettingsText()
	return settings.InMemorySettingsManager(&text, settings.ReportedSettingsPath(filepath.Join(dir, "settings.json")))
}

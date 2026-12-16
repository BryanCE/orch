package clienttest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DefaultSettings is a settings manager that touches no file, reported as dir's settings.json. Its text is the
// current schema version, a runtime, and every other setting at its default: the text settingsFixtureText({}) gives
// in TypeScript.
func DefaultSettings(t testing.TB, dir string) types.SettingsManager {
	t.Helper()
	text := fmt.Sprintf("{\n  \"schemaVersion\": %d,\n  \"runtime\": \"node\"\n}\n", settings.SETTINGS_SCHEMA)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return settings.InMemorySettingsManager(reg, orchd.Some(text), types.SettingsFilePath(filepath.Join(dir, "settings.json")))
}

// Package settings is the Go port of packages/orch/src/settings.
package settings

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	// SETTINGS_SCHEMA is the one settings.json schema version.
	SETTINGS_SCHEMA = 1
	// schema_version_key is the root key that names a settings file's shape.
	schema_version_key = "schemaVersion"

	// settings_check_no_fixed_path is the schema check for commands without fixed paths.
	settings_check_no_fixed_path = "no-fixed-path"
	// settings_check_command_pattern is the schema check for command patterns.
	settings_check_command_pattern = "command-pattern"
	// settings_check_http_url is the schema check for HTTP URLs.
	settings_check_http_url = "http-url"
	// settings_check_relative_path is the schema check for relative paths.
	settings_check_relative_path = "relative-path"

	// SETTINGS_FILE is the settings filename.
	SETTINGS_FILE = "settings.json"
)

// NOTIFY_DEFAULT_ON are the states a notify entry delivers on when it declares no on list.
var NOTIFY_DEFAULT_ON = []string{"blocked", "error", "done"}

// NOTIFY_IDS are every notification sink id, in schema order: orch's own sinks, then each plexer.
var NOTIFY_IDS = notifyIDs()

func notifyIDs() []string {
	ids := []string{"desktop", "webhook", "command", "sound"}
	for _, id := range orchd.BackendIdValues {
		if types.IsPlexer(id) {
			ids = append(ids, string(id))
		}
	}
	return ids
}

// notify_sink_field maps each notification sink with an additional field to that field's name.
var notify_sink_field = map[string]string{"webhook": "url", "command": "command"}

var settingsDefaultsOnce sync.Once
var settingsDefaults types.TunedSettings

func notifySimpleIDs() []string {
	ids := make([]string, 0, len(NOTIFY_IDS)-len(notify_sink_field))
	for _, id := range NOTIFY_IDS {
		if _, hasField := notify_sink_field[id]; !hasField {
			ids = append(ids, id)
		}
	}
	return ids
}

// SettingsDefaults decodes the default value of each setting from the generated protocol constant.
func SettingsDefaults() types.TunedSettings {
	settingsDefaultsOnce.Do(func() {
		if err := json.Unmarshal([]byte(orchd.SettingsDefaultsJSON), &settingsDefaults); err != nil {
			panic(err)
		}
	})
	return settingsDefaults
}

// isGlobalOnlyKey reports whether key, a dotted settings path, may live only in the global file: it is a
// global-only section or a global-only setting, as GlobalOnlyKeys lists them, or under one of them.
func isGlobalOnlyKey(key string) bool {
	for _, root := range GlobalOnlyKeys(SETTINGS_REGISTRY, globalOnlyOrder) {
		if key == root || strings.HasPrefix(key, root+".") {
			return true
		}
	}
	return false
}

// SettingsPath returns the path of an orch dir's settings.json.
func SettingsPath(orchDir string) types.SettingsFilePath {
	return types.SettingsFilePath(filepath.Join(orchDir, SETTINGS_FILE))
}

// projectSettingsPath marks a project's settings file path.
func projectSettingsPath(file string) types.SettingsFilePath {
	return types.SettingsFilePath(file)
}

// ReportedSettingsPath marks a settings file path named by orchd.
func ReportedSettingsPath(file string) types.SettingsFilePath {
	return types.SettingsFilePath(file)
}

// SettingsTemporaryPath returns the temporary path used while writing a settings file.
func SettingsTemporaryPath(file string, pid int) string {
	return file + "." + itoa(pid) + ".tmp"
}

// namesFile reports whether filename names the settings file base or the temporary file its write
// renames on. A directory watch must accept both: which of the two names the platform reports is not
// guaranteed.
func namesFile(base string, filename *string) bool {
	if filename == nil {
		return false
	}
	name := *filename
	return name == base || (strings.HasPrefix(name, base+".") && strings.HasSuffix(name, ".tmp"))
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

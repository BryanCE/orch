package settings

import (
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DeclaredRuntime returns the declared JS runtime for this install.
func DeclaredRuntime(settings types.OrchSettings) orchd.OrchRuntime {
	return settings.Runtime
}

// settingResolution holds the resolved value and its winning source.
type settingResolution struct {
	Value  orchd.JsonValue     `json:"value"`
	Source types.SettingSource `json:"source"`
}

// ResolveOptions gives a setting's optional values and fallback.
type ResolveOptions struct {
	Flag     *orchd.JsonValue `json:"flag,omitempty"`
	Project  *orchd.JsonValue `json:"project,omitempty"`
	Global   *orchd.JsonValue `json:"global,omitempty"`
	Fallback orchd.JsonValue  `json:"fallback"`
}

// ResolveWithSource resolves a setting with flag, project, global, and fallback precedence.
func ResolveWithSource(opts ResolveOptions) settingResolution {
	if opts.Flag != nil {
		return settingResolution{Value: *opts.Flag, Source: types.SettingSourceFlag}
	}
	if opts.Project != nil && hasFallbackShape(*opts.Project, opts.Fallback) {
		return settingResolution{Value: *opts.Project, Source: types.SettingSourceProject}
	}
	if opts.Global != nil && hasFallbackShape(*opts.Global, opts.Fallback) {
		return settingResolution{Value: *opts.Global, Source: types.SettingSourceGlobal}
	}
	return settingResolution{Value: opts.Fallback, Source: types.SettingSourceDefault}
}

// ResolveSetting resolves a setting with flag, project, global, and fallback precedence.
func ResolveSetting(opts ResolveOptions) orchd.JsonValue {
	return ResolveWithSource(opts).Value
}

func hasFallbackShape(value, fallback orchd.JsonValue) bool {
	valueKind := orchjson.JsonValueKind(value)
	fallbackKind := orchjson.JsonValueKind(fallback)
	if fallbackKind == '-' || fallbackKind >= '0' && fallbackKind <= '9' {
		return valueKind == '-' || valueKind >= '0' && valueKind <= '9'
	}
	return valueKind == fallbackKind
}

// AbsentSettingsMessage is the message shown when settings.json is absent.
func AbsentSettingsMessage(file string) string {
	return file + " does not exist - orch has no built-in settings and does nothing by default.\nRun: orch setup"
}

// LogLevelSettings is the logging section used to choose the effective log level.
type LogLevelSettings struct {
	Level types.LogLevel `json:"level"`
}

// LogSettings is the settings shape read by LogLevelFor.
type LogSettings struct {
	Logging LogLevelSettings `json:"logging"`
}

// LogLevelFor returns ORCH_LOG_LEVEL, else logging.level from settings, else the default.
func LogLevelFor(getenv func(string) string, settings LogSettings) types.LogLevel {
	if env := getenv("ORCH_LOG_LEVEL"); env != "" && types.LogLevel(env).Valid() {
		return types.LogLevel(env)
	}
	return settings.Logging.Level
}

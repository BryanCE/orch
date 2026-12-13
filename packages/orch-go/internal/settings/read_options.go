package settings

import (
	"reflect"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DeclaredRuntime returns the declared JS runtime for this install.
func DeclaredRuntime(settings types.OrchSettings) orchd.OrchRuntime {
	return settings.Runtime
}

// SettingResolution holds the resolved value and its winning source.
type SettingResolution[T any] struct {
	Value  T                   `json:"value"`
	Source types.SettingSource `json:"source"`
}

// ResolveOptions gives a setting's optional values and fallback.
type ResolveOptions[T any] struct {
	Flag     *T   `json:"flag,omitempty"`
	Project  *any `json:"project,omitempty"`
	Install  *any `json:"install,omitempty"`
	Fallback T    `json:"fallback"`
}

// ResolveWithSource resolves a setting with flag, project, install, and fallback precedence.
func ResolveWithSource[T any](opts ResolveOptions[T]) SettingResolution[T] {
	if opts.Flag != nil {
		return SettingResolution[T]{Value: *opts.Flag, Source: types.SettingSourceFlag}
	}
	if opts.Project != nil && hasFallbackShape(*opts.Project, opts.Fallback) {
		if value, ok := (*opts.Project).(T); ok {
			return SettingResolution[T]{Value: value, Source: types.SettingSourceProject}
		}
	}
	if opts.Install != nil && hasFallbackShape(*opts.Install, opts.Fallback) {
		if value, ok := (*opts.Install).(T); ok {
			return SettingResolution[T]{Value: value, Source: types.SettingSourceInstall}
		}
	}
	return SettingResolution[T]{Value: opts.Fallback, Source: types.SettingSourceDefault}
}

// ResolveSetting resolves a setting with flag, project, install, and fallback precedence.
func ResolveSetting[T any](opts ResolveOptions[T]) T {
	return ResolveWithSource(opts).Value
}

func hasFallbackShape(value any, fallback any) bool {
	switch fallback.(type) {
	case bool:
		_, ok := value.(bool)
		return ok
	case float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		switch value.(type) {
		case float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		}
		return false
	case string:
		_, ok := value.(string)
		return ok
	default:
		fallbackValue := reflect.ValueOf(fallback)
		valueValue := reflect.ValueOf(value)
		if fallbackValue.IsValid() && (fallbackValue.Kind() == reflect.Slice || fallbackValue.Kind() == reflect.Array) {
			return valueValue.IsValid() && (valueValue.Kind() == reflect.Slice || valueValue.Kind() == reflect.Array)
		}
		return valueValue.IsValid() && fallbackValue.IsValid() && valueValue.Kind() == reflect.Map && fallbackValue.Kind() == reflect.Map
	}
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

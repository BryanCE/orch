package settings_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSchemaParity(t *testing.T) {
	answers := schemaAnswers()
	var processID int
	for _, call := range parity.LiveCalls(t, "scripts/parity/settings/schema.ts") {
		switch call.Fn {
		case "processId":
			if err := json.Unmarshal(call.Result, &processID); err != nil {
				t.Fatal(err)
			}
		case "SettingsTemporaryPath":
			parity.Same(t, call, settings.SettingsTemporaryPath(parity.Arg[string](t, call, 0), processID))
		case "SettingsDefaults":
			checkSettingsDefaults(t, call)
		default:
			answer, known := answers[call.Fn]
			if !known {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			parity.Same(t, call, answer(t, call))
		}
	}
}

// checkSettingsDefaults compares the registry's defaults with the TypeScript ones, and names the
// fleet, mail and queue values when they differ.
func checkSettingsDefaults(t *testing.T, call parity.Call) {
	got := settings.TestRegistry(t).Defaults()
	parity.Same(t, call, got)
	var expected struct {
		Fleet struct {
			MaxAgentsPerPack int64 `json:"max_agents_per_pack"`
		} `json:"fleet"`
		Mail struct {
			ToWorker string `json:"to_worker"`
		} `json:"mail"`
		Queue struct {
			MaxRetries int64 `json:"max_retries"`
		} `json:"queue"`
	}
	if err := json.Unmarshal(call.Result, &expected); err != nil {
		t.Fatal(err)
	}
	if got.Fleet.MaxAgentsPerPack != expected.Fleet.MaxAgentsPerPack || string(got.Mail.ToWorker) != expected.Mail.ToWorker || got.Queue.MaxRetries != expected.Queue.MaxRetries {
		t.Fatalf("settings defaults differ from TypeScript: fleet=%d mail=%q queue=%d", got.Fleet.MaxAgentsPerPack, got.Mail.ToWorker, got.Queue.MaxRetries)
	}
}

// schemaAnswers maps each TypeScript name the parity script reads to the Go answer for one call.
func schemaAnswers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"SETTINGS_SCHEMA":                func(t *testing.T, call parity.Call) any { return settings.SETTINGS_SCHEMA },
		"SCHEMA_VERSION_KEY":             func(t *testing.T, call parity.Call) any { return settings.Schema_version_key },
		"SETTINGS_CHECK_NO_FIXED_PATH":   func(t *testing.T, call parity.Call) any { return settings.Settings_check_no_fixed_path },
		"SETTINGS_CHECK_COMMAND_PATTERN": func(t *testing.T, call parity.Call) any { return settings.Settings_check_command_pattern },
		"SETTINGS_CHECK_HTTP_URL":        func(t *testing.T, call parity.Call) any { return settings.Settings_check_http_url },
		"SETTINGS_CHECK_RELATIVE_PATH":   func(t *testing.T, call parity.Call) any { return settings.Settings_check_relative_path },
		"NOTIFY_DEFAULT_ON":              func(t *testing.T, call parity.Call) any { return settings.NOTIFY_DEFAULT_ON },
		"MONITOR_DEFAULT_ON":             func(t *testing.T, call parity.Call) any { return settings.TestRegistry(t).Defaults().Monitor.On },
		"NOTIFY_IDS":                     func(t *testing.T, call parity.Call) any { return settings.NOTIFY_IDS },
		"NOTIFY_SINK_FIELD":              func(t *testing.T, call parity.Call) any { return settings.Notify_sink_field },
		"NOTIFY_SIMPLE_IDS":              func(t *testing.T, call parity.Call) any { return settings.NotifySimpleIDs() },
		"GLOBAL_ONLY_KEYS": func(t *testing.T, call parity.Call) any {
			return settings.GlobalOnlyKeys(settings.TestRegistry(t).Specs(), settings.TestRegistry(t).GlobalOnlyOrder())
		},
		"SETTINGS_FILE": func(t *testing.T, call parity.Call) any { return settings.SETTINGS_FILE },
		"IsGlobalOnlyKey": func(t *testing.T, call parity.Call) any {
			return settings.TestRegistry(t).IsGlobalOnlyKey(parity.Arg[string](t, call, 0))
		},
		"SettingsPath": func(t *testing.T, call parity.Call) any { return settings.SettingsPath(parity.Arg[string](t, call, 0)) },
		"ProjectSettingsPath": func(t *testing.T, call parity.Call) any {
			return types.SettingsFilePath(parity.Arg[string](t, call, 0))
		},
		"ReportedSettingsPath": func(t *testing.T, call parity.Call) any {
			return types.SettingsFilePath(parity.Arg[string](t, call, 0))
		},
		"NamesFile": func(t *testing.T, call parity.Call) any {
			return settings.NamesFile(parity.Arg[string](t, call, 0), parity.Arg[orchd.Optional[string]](t, call, 1))
		},
	}
}

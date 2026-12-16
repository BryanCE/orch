package settings

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSchemaParity(t *testing.T) {
	var processID int
	for _, call := range parity.LiveCalls(t, "scripts/parity/settings/schema.ts") {
		switch call.Fn {
		case "SETTINGS_SCHEMA":
			parity.Same(t, call, SETTINGS_SCHEMA)
		case "SCHEMA_VERSION_KEY":
			parity.Same(t, call, schema_version_key)
		case "SETTINGS_CHECK_NO_FIXED_PATH":
			parity.Same(t, call, settings_check_no_fixed_path)
		case "SETTINGS_CHECK_COMMAND_PATTERN":
			parity.Same(t, call, settings_check_command_pattern)
		case "SETTINGS_CHECK_HTTP_URL":
			parity.Same(t, call, settings_check_http_url)
		case "SETTINGS_CHECK_RELATIVE_PATH":
			parity.Same(t, call, settings_check_relative_path)
		case "NOTIFY_DEFAULT_ON":
			parity.Same(t, call, NOTIFY_DEFAULT_ON)
		case "MONITOR_DEFAULT_ON":
			parity.Same(t, call, testRegistry(t).Defaults().Monitor.On)
		case "NOTIFY_IDS":
			parity.Same(t, call, NOTIFY_IDS)
		case "NOTIFY_SINK_FIELD":
			parity.Same(t, call, notify_sink_field)
		case "NOTIFY_SIMPLE_IDS":
			parity.Same(t, call, notifySimpleIDs())
		case "GLOBAL_ONLY_KEYS":
			parity.Same(t, call, GlobalOnlyKeys(testRegistry(t).Specs(), testRegistry(t).globalOnlyOrder))
		case "SETTINGS_FILE":
			parity.Same(t, call, SETTINGS_FILE)
		case "SettingsDefaults":
			got := testRegistry(t).Defaults()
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
		case "IsGlobalOnlyKey":
			parity.Same(t, call, testRegistry(t).isGlobalOnlyKey(parity.Arg[string](t, call, 0)))
		case "SettingsPath":
			parity.Same(t, call, SettingsPath(parity.Arg[string](t, call, 0)))
		case "ProjectSettingsPath":
			parity.Same(t, call, types.SettingsFilePath(parity.Arg[string](t, call, 0)))
		case "ReportedSettingsPath":
			parity.Same(t, call, types.SettingsFilePath(parity.Arg[string](t, call, 0)))
		case "processId":
			if err := json.Unmarshal(call.Result, &processID); err != nil {
				t.Fatal(err)
			}
		case "SettingsTemporaryPath":
			parity.Same(t, call, SettingsTemporaryPath(parity.Arg[string](t, call, 0), processID))
		case "NamesFile":
			parity.Same(t, call, namesFile(parity.Arg[string](t, call, 0), parity.Arg[orchd.Optional[string]](t, call, 1)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

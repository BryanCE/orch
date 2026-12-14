// parity: live
import { call, printCalls } from "../calls.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import {
  GLOBAL_ONLY_KEYS,
  MONITOR_DEFAULT_ON,
  NOTIFY_DEFAULT_ON,
  NOTIFY_IDS,
  NOTIFY_SIMPLE_IDS,
  NOTIFY_SINK_FIELD,
  SCHEMA_VERSION_KEY,
  SETTINGS_CHECKS,
  SETTINGS_DEFAULTS,
  SETTINGS_FILE,
  SETTINGS_SCHEMA,
  isGlobalOnlyKey,
  namesFile,
  projectSettingsPath,
  reportedSettingsPath,
  settingsPath,
  settingsTemporaryPath,
} from "../../../src/settings/schema.ts";

const calls = [
  call("SETTINGS_SCHEMA", () => SETTINGS_SCHEMA),
  call("SCHEMA_VERSION_KEY", () => SCHEMA_VERSION_KEY),
  call("SETTINGS_CHECK_NO_FIXED_PATH", () => SETTINGS_CHECKS.noFixedPath),
  call("SETTINGS_CHECK_COMMAND_PATTERN", () => SETTINGS_CHECKS.commandPattern),
  call("SETTINGS_CHECK_HTTP_URL", () => SETTINGS_CHECKS.httpUrl),
  call("SETTINGS_CHECK_RELATIVE_PATH", () => SETTINGS_CHECKS.relativePath),
  call("NOTIFY_DEFAULT_ON", () => NOTIFY_DEFAULT_ON),
  call("MONITOR_DEFAULT_ON", () => MONITOR_DEFAULT_ON),
  call("NOTIFY_IDS", () => NOTIFY_IDS),
  call("NOTIFY_SINK_FIELD", () => NOTIFY_SINK_FIELD),
  call("NOTIFY_SIMPLE_IDS", () => NOTIFY_SIMPLE_IDS),
  call("GLOBAL_ONLY_KEYS", () => GLOBAL_ONLY_KEYS),
  call("SETTINGS_FILE", () => SETTINGS_FILE),
  call("SettingsDefaults", () => SETTINGS_DEFAULTS),
  ...["", "runtime", "runtime.foo", "fleet", "fleet.cross_space", "fleet.max_depth", "notify.extra", "unknown"].map((key) => call("IsGlobalOnlyKey", isGlobalOnlyKey, key)),
  call("SettingsPath", settingsPath, orchDirAt("/orch")),
  call("processId", () => process.pid),
  call("ProjectSettingsPath", projectSettingsPath, ".orch/settings.json"),
  call("ReportedSettingsPath", reportedSettingsPath, "/other/settings.json"),
  call("SettingsTemporaryPath", settingsTemporaryPath, "/orch/settings.json"),
  ...[null, "settings.json", "settings.json.321.tmp", "settings.json.tmp", "other.json", "xsettings.json", "settings.json.321.TMP"].map((name) => call("NamesFile", namesFile, "settings.json", name)),
];

printCalls(calls);

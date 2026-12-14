import { call, printCalls } from "../calls.ts";
import { allowedModelPatterns, allowlistWithDefault, absentSettingsMessage, declaredRuntime, logLevelFor, matchesModelPattern, resolveSetting, resolveWithSource, settingsFromFile } from "../../../src/settings/read.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import type { AdapterId } from "../../../src/types/adapter.ts";

const settings: OrchSettings = settingsFromFile("settings.json", { schemaVersion: 1, runtime: "node", enabled: { adapters: [], backends: [] } });
const harness: AdapterId = "claude";
const emptyRecord: Record<string, string> = {};
const emptyStrings: string[] = [];
const logSetting = { logging: SETTINGS_DEFAULTS.logging };
const configured = (env: string | undefined, value: typeof logSetting) => {
  if (env === undefined) delete process.env.ORCH_LOG_LEVEL;
  else process.env.ORCH_LOG_LEVEL = env;
  return logLevelFor(value);
};
const sourceResolutions = [
  { fallback: true },
  { flag: false, project: true, global: false, fallback: true },
  { project: "wrong", global: "valid", fallback: true },
];
const settingResolutions: { flag?: unknown; project?: unknown; global?: unknown; fallback: unknown }[] = [
  { fallback: true },
  { flag: false, project: true, global: false, fallback: true },
  { project: "wrong", global: "valid", fallback: true },
  { project: ["project"], global: ["global"], fallback: emptyStrings },
  { project: { key: "project" }, global: { key: "global" }, fallback: emptyRecord },
  { project: 7, global: 3, fallback: 1 },
];
const calls = [
  call("declaredRuntime", declaredRuntime, settings),
  ...sourceResolutions.map((options) => call("resolveWithSource", resolveWithSource, options)),
  ...settingResolutions.map((options) => call("resolveSetting", resolveSetting, options)),
  ...[undefined, "info", "invalid", "debug"].map((value) => call("logLevelFor", configured, value, logSetting)),
  ...["settings.json", "/tmp/missing settings.json"].map((file) => call("absentSettingsMessage", absentSettingsMessage, file)),
  ...[[], ["claude-*"], ["pi"]].map((patterns) => call("allowlistWithDefault", allowlistWithDefault, patterns, "claude-sonnet-4")),
  ...["claude-sonnet-4", "pi"].map((model) => call("matchesModelPattern", matchesModelPattern, ["claude-*"], model)),
  ...[settings].map((value) => call("allowedModelPatterns", allowedModelPatterns, value, harness)),
];
printCalls(calls);

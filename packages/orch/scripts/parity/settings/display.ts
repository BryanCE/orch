import { call, printCalls } from "../calls.ts";
import { displaySetting, displayValue, layerLabel } from "../../../src/settings/display.ts";
import { reportedSettingsPath } from "../../../src/settings/schema.ts";
import { settingsValues } from "../../../src/settings/read.ts";
import type { OrchSettings, SettingKind } from "../../../src/types/settings.ts";
import type { SettingsManager } from "../../../src/types/services.ts";

const settings: OrchSettings = { ...settingsValues({}), runtime: "node", enabled: { adapters: [], backends: [] } };

const manager = (kind: "project" | "install"): SettingsManager => ({
  scope: kind === "install" ? { kind: "install" } : { kind: "project", directory: "/tmp/project", install: manager("install") },
  file: reportedSettingsPath("/tmp/settings.json"),
  current: () => settings,
  currentOrNull: () => settings,
  effective: () => settingsValues({}),
  text: () => null,
  reload: () => settings,
  update: () => undefined,
});
const sinks: SettingKind = { kind: "sinks", choices: ["desktop", "webhook"], fields: { webhook: { name: "url" } }, states: ["done"], defaultStates: ["blocked", "done"] };
const ordinary: SettingKind = { kind: "text" };

printCalls([
  call("layerLabel", layerLabel, manager("project")),
  call("layerLabel", layerLabel, manager("install")),
  ...[null, "text", 3, true, { a: [1, "x"] }, ["x", 2]].map((value) => call("displayValue", displayValue, value)),
  call("displaySetting", displaySetting, [], sinks),
  call("displaySetting", displaySetting, [{ id: "desktop", on: ["done"] }, { id: "webhook", url: "https://x", on: ["blocked"] }, { id: "webhook" }, 3], sinks),
  call("displaySetting", displaySetting, "plain", sinks),
  call("displaySetting", displaySetting, ["plain"], ordinary),
]);

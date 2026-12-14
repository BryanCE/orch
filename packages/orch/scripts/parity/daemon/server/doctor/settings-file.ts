// parity: live
import { call, printCalls } from "../../../calls.ts";
import { callAsync } from "../../client/fake-orchd.ts";
import { checkCommandLocks, checkProjectSettings, checkSpawnLimits, isDrvFsPath } from "../../../../../src/daemon/server/doctor/settings-file.ts";
import { SETTINGS_DEFAULTS, SETTINGS_SCHEMA } from "../../../../../src/settings/schema.ts";
import { parseSettingsText, settingsFromFile } from "../../../../../src/settings/read.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";
import type { ProjectSettings } from "../../../../../src/settings/project.ts";

const root = parseSettingsText(JSON.stringify({
  schemaVersion: SETTINGS_SCHEMA,
  runtime: "node",
  enabled: { adapters: ["pi"], backends: [] },
  ...SETTINGS_DEFAULTS,
}), "settings.json").settings;
const base = settingsFromFile("settings.json", root);
const caps: OrchSettings = {
  ...base,
  fleet: { ...base.fleet, max_agents_total: 5, max_agents_per_space: { alpha: 6, beta: 4 } },
};
const patterns: OrchSettings = {
  ...base,
  locked_commands: { ...base.locked_commands, commands: ["git push"] },
  gated_commands: ["rm -rf"],
  denied_commands: { ...base.denied_commands, commands: ["curl bad"] },
};
const invalidProject: ProjectSettings = {
  file: ".orch/settings.json",
  state: { kind: "invalid", message: "invalid project file" },
  settings: base,
  values: null,
};
const noneProject: ProjectSettings = { file: ".orch/settings.json", state: { kind: "none" }, settings: base, values: null };
const noFileProject: ProjectSettings = { file: null, state: { kind: "none" }, settings: base, values: null };
const okProject: ProjectSettings = { file: ".orch/settings.json", state: { kind: "ok" }, settings: base, values: null };

const asyncCalls = await Promise.all([
  callAsync("checkSpawnLimits", (settings: OrchSettings | null) => checkSpawnLimits(settings), null),
  callAsync("checkSpawnLimits", (settings: OrchSettings | null) => checkSpawnLimits(settings), base),
  callAsync("checkSpawnLimits", (settings: OrchSettings | null) => checkSpawnLimits(settings), caps),
  callAsync("checkCommandLocks", (settings: OrchSettings | null, gated: string[]) => checkCommandLocks(settings, (id) => gated.includes(id)), null, []),
  callAsync("checkCommandLocks", (settings: OrchSettings | null, gated: string[]) => checkCommandLocks(settings, (id) => gated.includes(id)), patterns, ["pi"]),
  callAsync("checkCommandLocks", (settings: OrchSettings | null, gated: string[]) => checkCommandLocks(settings, (id) => gated.includes(id)), patterns, []),
  callAsync("checkProjectSettings", (project: ProjectSettings | null) => checkProjectSettings(project), null),
  callAsync("checkProjectSettings", (project: ProjectSettings | null) => checkProjectSettings(project), noFileProject),
  callAsync("checkProjectSettings", (project: ProjectSettings | null) => checkProjectSettings(project), noneProject),
  callAsync("checkProjectSettings", (project: ProjectSettings | null) => checkProjectSettings(project), invalidProject),
  callAsync("checkProjectSettings", (project: ProjectSettings | null) => checkProjectSettings(project), okProject),
]);
const syncCalls = [
  call("isDrvFsPath", isDrvFsPath, ""),
  call("isDrvFsPath", isDrvFsPath, "/mnt/c/orch"),
  call("isDrvFsPath", isDrvFsPath, "/MNT/c/orch"),
  call("isDrvFsPath", isDrvFsPath, "/mnt"),
  call("isDrvFsPath", isDrvFsPath, "/home/user/orch"),
];
printCalls([...asyncCalls, ...syncCalls]);

import { call, printCalls } from "../calls.ts";
import { installOnlySettings, mergeProjectSettings, parseProjectSettingsRoot, parseProjectSettingsText, validProjectSettings } from "../../../src/settings/project.ts";
import { PROJECT_SETTINGS_FILE_SCHEMA, SETTINGS_DEFAULTS, settingsPath } from "../../../src/settings/schema.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { ProjectSettings } from "../../../src/settings/project.ts";
import type { SettingsManager } from "../../../src/types/services.ts";

const install = settingsFixtureValue();
const values = PROJECT_SETTINGS_FILE_SCHEMA.parse({ defaults: { worktree: true } });
const project: ProjectSettings = {
  file: "/project/.orch/settings.json",
  state: { kind: "ok" },
  settings: install,
  values,
};
const manager: SettingsManager = {
  file: settingsPath(orchDirAt("/orch")),
  scope: { kind: "install" },
  current: () => install,
  currentOrNull: () => install,
  effective: () => SETTINGS_DEFAULTS,
  text: () => null,
  reload: () => install,
  update: () => undefined,
};

printCalls([
  call("parseProjectSettingsRoot", parseProjectSettingsRoot, {}, "/project/.orch/settings.json", "/orch/settings.json"),
  call("parseProjectSettingsRoot", parseProjectSettingsRoot, { defaults: { worktree: true } }, "/project/.orch/settings.json", "/orch/settings.json"),
  call("parseProjectSettingsRoot", parseProjectSettingsRoot, { runtime: "node" }, "/project/.orch/settings.json", "/orch/settings.json"),
  call("parseProjectSettingsRoot", parseProjectSettingsRoot, { fleet: { cross_space: true } }, "/project/.orch/settings.json", "/orch/settings.json"),
  call("parseProjectSettingsText", parseProjectSettingsText, "{}", "/project/.orch/settings.json", "/orch/settings.json"),
  call("parseProjectSettingsText", parseProjectSettingsText, "{", "/project/.orch/settings.json", "/orch/settings.json"),
  call("mergeProjectSettings", mergeProjectSettings, "/project/.orch/settings.json", install, values),
  call("installOnlySettings", installOnlySettings, manager),
  call("validProjectSettings", validProjectSettings, project),
  call("validProjectSettings", validProjectSettings, { ...project, state: { kind: "invalid", message: "invalid project file" }, values: null }),
]);

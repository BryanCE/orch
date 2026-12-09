/** Facts about the settings that guard what an agent may do: for every key in the settings
 *  registry, whether src/policy/agent-settings.ts lets an agent write it, whether it lets the human
 *  allow an agent to write it, and whether src/settings/project.ts lets a project file set it. */
import { guardSettingRefusal, agentMayWriteSetting } from "../../../src/policy/agent-settings.ts";
import { parseProjectSettingsRoot } from "../../../src/settings/project.ts";
import { SETTINGS_REGISTRY } from "../../../src/settings/registry.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { valueAtPath } from "../../../src/util.ts";
import { bendBool, bendDef, bendList, bendString, type FactsFile } from "../bend.ts";

/** A project file setting `key` to its default, nested as the file nests it. */
function projectFileWith(key: string): Record<string, unknown> {
  const path = key.split(".");
  let value: unknown = valueAtPath(SETTINGS_DEFAULTS, path);
  for (const part of [...path].reverse()) value = { [part]: value };
  return { schemaVersion: 1, ...(typeof value === "object" && value !== null ? value : {}) };
}

function projectSets(key: string): boolean {
  try {
    parseProjectSettingsRoot(projectFileWith(key), "project", "install");
    return true;
  } catch {
    return false;
  }
}

function row(key: string): string {
  const section = key.split(".")[0] ?? key;
  const allowed = { agents: { ...SETTINGS_DEFAULTS.agents, writable_settings: [key] } };
  const fields = [bendString(section), bendString(key), bendBool(agentMayWriteSetting(allowed, key)), bendBool(guardSettingRefusal(key) === null), bendBool(projectSets(key))];
  return `GuardSettings.GuardRow{${fields.join(", ")}}`;
}

export function facts(): FactsFile {
  const rows = SETTINGS_REGISTRY.map((spec) => row(spec.key));
  return { topic: "GuardSettings", defs: [bendDef("Every registry key: its section, whether an agent may write it once listed, whether an agent can be allowed to write it, and whether a project file may set it.", "guard_rows", "List<GuardSettings.GuardRow>", bendList(rows))] };
}

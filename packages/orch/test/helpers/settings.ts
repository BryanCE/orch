import { claudeSettingsPath, claudePluginDir, CLAUDE_MOD_FILE } from "../../src/adapters/claude-plugin.ts";
import { CLAUDE_HOOK_EVENTS, claudeHooksSettingsPath } from "../../src/adapters/claude-hooks.ts";
import type { OrchDir } from "../../src/types/core.ts";
import { mkdirSync, writeFileSync } from "node:fs";
import * as path from "node:path";
import { type ProjectSettingsFile, SETTINGS_SCHEMA, settingsPath } from "../../src/settings/schema.ts";
import { isRecord } from "../../src/util.ts";
import { parseSettingsText, settingsFromFile } from "../../src/settings/read.ts";
import type { OrchSettings } from "../../src/types/settings.ts";

/** Derive an `enabled` composition from `defaults.adapter`/`defaults.backend` so fixtures that only set
 * a default stay valid under settings.json's membership validation, unless the fixture already specifies one. */
function deriveEnabled(settings: Record<string, unknown>): { adapters: string[]; backends: string[] } | undefined {
  if ("enabled" in settings) return undefined;
  const defaults = isRecord(settings.defaults) ? settings.defaults : undefined;
  const adapter = defaults?.adapter;
  const backend = defaults?.backend;
  if (typeof adapter !== "string" && typeof backend !== "string") return undefined;
  return {
    adapters: typeof adapter === "string" ? [adapter] : [],
    backends: typeof backend === "string" ? [backend] : [],
  };
}

/** The settings.json text a fixture would write. Same shape rules as `writeSettingsFixture`. */
export function settingsFixtureText(settings: Record<string, unknown> = {}): string {
  const enabled = deriveEnabled(settings);
  const body = enabled ? { enabled, ...settings } : { ...settings };
  return JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, runtime: "node", ...body }, null, 2) + "\n";
}

/** The settings orch reads from a fixture's settings.json, through the real reader: every
 *  default filled, so a test never spells out a section it does not care about. */
export function settingsFixtureValue(settings: Record<string, unknown> = {}, file = "settings.json"): OrchSettings {
  return settingsFromFile(file, parseSettingsText(settingsFixtureText(settings), file).settings);
}

/** Write a schemaVersion-stamped settings.json fixture into an orch dir. Returns the file path.
 * `runtime` is a required top-level key with no default-on-read, so fixtures get `node` unless
 * they declare their own — a fixture testing the absent/invalid runtime passes it explicitly. */
export function writeSettingsFixture(orchDir: OrchDir, settings: Record<string, unknown> = {}): string {
  mkdirSync(orchDir, { recursive: true });
  const file = settingsPath(orchDir);
  writeFileSync(file, settingsFixtureText(settings));
  return file;
}

/** Write raw text as `<directory>/.orch/settings.json`, the default project file. Returns its path. */
export function writeProjectSettingsText(directory: string, text: string): string {
  const file = path.join(directory, ".orch", "settings.json");
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, text);
  return file;
}

/** Write a schemaVersion-stamped project file into `directory`. Returns its path. */
export function writeProjectSettingsFixture(directory: string, settings: ProjectSettingsFile): string {
  return writeProjectSettingsText(directory, JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, ...settings }, null, 2) + "\n");
}

/** The settings and plugin module a Claude launch needs. */
export function writeClaudeGlobalSettings(orchDir: OrchDir): string {
  const file = claudeSettingsPath(orchDir);
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, "{}\n");
  const register = path.join(claudePluginDir(orchDir), CLAUDE_MOD_FILE);
  mkdirSync(path.dirname(register), { recursive: true });
  writeFileSync(register, "export function register() {}\n");
  return file;
}

/** The install's hooks file, which a hooks launch reads in place of the plugin. */
export function writeClaudeHooksSettings(orchDir: OrchDir): string {
  const file = claudeHooksSettingsPath(orchDir);
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, `${JSON.stringify({ hooks: Object.fromEntries(CLAUDE_HOOK_EVENTS.map((event) => [event, []])) })}\n`);
  return file;
}

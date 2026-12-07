import { isNameUnderAny } from "../text.ts";
import type { OrchSettings } from "../types/settings.ts";

/** The setting that lists the other settings an agent may write.
 *  It never lists itself: only the human widens what an agent may change. */
export const WRITABLE_SETTINGS_KEY = "agents.writable_settings";

/** The settings that guard what an agent may do: the commands that need the human's grant, the
 *  commands an agent may never run, the settings an agent may write, how grants are approved, and
 *  which orch releases install and how.
 *  Only the human writes them: no agent is ever allowed one, an allow list naming one allows
 *  nothing, and a project file never holds one (schema.ts INSTALL_ONLY_SECTIONS). Held to
 *  laws/GuardSettings.bend. */
export const GUARD_SECTIONS = ["gated_commands", "denied_commands", "agents", "grants", "update"] as const;

/** True when `key`, a dotted settings path, guards what an agent may do. */
export function isGuardSetting(key: string): boolean {
  return isNameUnderAny(key, GUARD_SECTIONS, ".");
}

/** Why `key` is never agent-writable, or null when the human may allow it. */
export function guardSettingRefusal(key: string): string | null {
  return isGuardSetting(key) ? `${key} guards what agents may do: only you write it, and no agent is ever allowed to write it.` : null;
}

/** Whether a spawned agent or a harness session may write `key`.
 *  The operator, a raw terminal, is the human and is never asked. */
export function agentMayWriteSetting(settings: Pick<OrchSettings, "agents">, key: string): boolean {
  if (isGuardSetting(key)) return false;
  return settings.agents.writable_settings.includes(key);
}

/** The keys an agent may write, as the human reads them. */
function agentWritableKeys(settings: OrchSettings): string[] {
  return settings.agents.writable_settings.filter((allowed) => !isGuardSetting(allowed));
}

/** The allow list with `key` in it. Order is kept; a key is listed once. */
export function allowAgentSetting(settings: OrchSettings, key: string): string[] {
  const current = agentWritableKeys(settings);
  return current.includes(key) ? current : [...current, key];
}

/** The allow list without `key`. */
export function disallowAgentSetting(settings: OrchSettings, key: string): string[] {
  return agentWritableKeys(settings).filter((held) => held !== key);
}

/** The refusal an agent reads when it writes a key outside its allow list. */
export function agentSettingRefusal(settings: OrchSettings, key: string): string {
  const allowed = agentWritableKeys(settings);
  const may = allowed.length ? allowed.join(", ") : "(none)";
  return `${key} is operator-only for an agent. An agent may set: ${may}. The human widens that with: orch settings allow ${key}`;
}

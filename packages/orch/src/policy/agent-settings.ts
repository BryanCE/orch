import type { OrchSettings } from "../types/settings.ts";

/** The setting that grants an agent write access to other settings.
 *  It never grants itself: only the human widens what an agent may change. */
export const AGENT_SETTINGS_GRANT = "agents.writable_settings";

/** The settings that guard what an agent may do: the commands that need the human's grant, the
 *  commands an agent may never run, the settings an agent may write, how grants are approved, and
 *  which orch releases install and how.
 *  Only the human writes them: no agent is ever granted one, a grant list naming one grants
 *  nothing, and a project file never holds one (schema.ts INSTALL_ONLY_SECTIONS). Held to
 *  laws/GuardSettings.bend. */
export const GUARD_SECTIONS = ["gated_commands", "denied_commands", "agents", "grants", "update"] as const;

/** True when `key`, a dotted settings path, guards what an agent may do. */
export function isGuardSetting(key: string): boolean {
  return GUARD_SECTIONS.some((section) => key === section || key.startsWith(`${section}.`));
}

/** Why `key` is never granted to an agent, or null when the human may grant it. */
export function agentGrantRefusal(key: string): string | null {
  return isGuardSetting(key) ? `${key} guards what agents may do: only you write it, and no agent is ever granted it.` : null;
}

/** Whether a spawned agent or a harness session may write `key`.
 *  The operator, a raw terminal, is the human and is never asked. */
export function agentMayWriteSetting(settings: Pick<OrchSettings, "agents">, key: string): boolean {
  if (isGuardSetting(key)) return false;
  return settings.agents.writable_settings.includes(key);
}

/** The keys an agent may write, as the human reads them. */
function agentWritableKeys(settings: OrchSettings): string[] {
  return settings.agents.writable_settings.filter((granted) => !isGuardSetting(granted));
}

/** The grant list with `key` in it. Order is kept; a key is listed once. */
export function grantAgentSetting(settings: OrchSettings, key: string): string[] {
  const current = agentWritableKeys(settings);
  return current.includes(key) ? current : [...current, key];
}

/** The grant list without `key`. */
export function revokeAgentSetting(settings: OrchSettings, key: string): string[] {
  return agentWritableKeys(settings).filter((held) => held !== key);
}

/** The refusal an agent reads when it writes a key outside its grant. */
export function agentSettingRefusal(settings: OrchSettings, key: string): string {
  const allowed = agentWritableKeys(settings);
  const may = allowed.length ? allowed.join(", ") : "(none)";
  return `${key} is operator-only for an agent. An agent may set: ${may}. The human widens that with: orch settings grant ${key}`;
}

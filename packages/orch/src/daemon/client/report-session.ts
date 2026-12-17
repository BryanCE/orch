import { launchCredential } from "../../identity/launch.ts";
import { envOrchDir } from "../../orch-dir.ts";
import { readSettingsFile, settingsValues } from "../../settings/read.ts";
import { settingsPath } from "../../settings/schema.ts";
import type { OrchDir } from "../../types/core.ts";

export type PresenceSession =
  | { readonly kind: "not-orch" }
  | { readonly kind: "ok"; readonly key: string; readonly orchDir: OrchDir; readonly settings: ReturnType<typeof settingsValues> };

/** Resolve the reporting session's identity, orch root and settings. Only an agent orch
 *  spawned carries a launch credential; any other session has nothing to report. */
export function presenceSession(getenv: (name: string) => string | undefined): PresenceSession {
  const key = launchCredential(getenv);
  if (key === null) return { kind: "not-orch" };
  const orchDir = envOrchDir(getenv);
  const file = readSettingsFile(settingsPath(orchDir));
  if (file === null) return { kind: "not-orch" };
  return { kind: "ok", key, orchDir, settings: settingsValues(file) };
}

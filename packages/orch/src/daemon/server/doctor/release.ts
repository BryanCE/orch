// Whether a newer orch is out on the human's release channel. A registry orch cannot reach is a
// warning, never a failure: the install works offline.
import { errorMessage, packageManifest } from "../../../util.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import type { UpdateSettings } from "../../../types/settings.ts";
import { checkRelease, type Fetcher } from "../update.ts";

const ID = "orch-release";
const LABEL = "orch release";

export async function checkOrchRelease(update: UpdateSettings | null, fetcher: Fetcher): Promise<CheckResult> {
  if (update === null) return { id: ID, label: LABEL, status: "skip", detail: "settings unavailable" };
  if (!update.check) return { id: ID, label: LABEL, status: "skip", detail: "update.check is off" };
  try {
    const release = await checkRelease(update, packageManifest(), fetcher);
    if (release.newer) return { id: ID, label: LABEL, status: "warn", detail: `orch ${release.latest} is out on the ${release.channel} channel; you have ${release.installed}. Run orch update` };
    return { id: ID, label: LABEL, status: "ok", detail: `orch ${release.installed} is the newest ${release.channel} release` };
  } catch (error) {
    return { id: ID, label: LABEL, status: "warn", detail: errorMessage(error) };
  }
}

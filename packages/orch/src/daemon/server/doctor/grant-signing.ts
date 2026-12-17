// How this host approves grants, for the human to see in orch doctor. Not chosen is a warning:
// no grant is approved until the human chooses. orch's own grants say garm is the stronger layer.
import type { OrchDir } from "../../../types/core.ts";
import type { Machine } from "../../../machine.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import { guardOf } from "../../../grants/registry.ts";
import { errorMessage } from "../../../util.ts";
import type { GrantSettings } from "../../../types/settings.ts";

const ID = "grant-signing";
const LABEL = "Grants";

export function checkGrantSigning(orchDir: OrchDir, grants: GrantSettings | null, getenv: Machine["getenv"], environ: Machine["environ"]): CheckResult {
  if (grants === null) return { id: ID, label: LABEL, status: "skip", detail: "settings.json is unreadable, so orch cannot ask garm" };
  let signing;
  try {
    signing = guardOf(orchDir, grants, getenv, environ).signing();
  } catch (error: unknown) {
    return { id: ID, label: LABEL, status: "fail", detail: `no grant can be approved: ${errorMessage(error)}` };
  }
  if (signing === null) {
    return { id: ID, label: LABEL, status: "warn", detail: "not chosen: no grant can be approved. Choose in orch settings, on the grants.signer row" };
  }
  if (signing.kind === "orch") {
    return { id: ID, label: LABEL, status: "ok", detail: "level 1, orch's own grants: your answer in your own terminal approves a grant. garm with a signer is stronger: choose tpm, pin or hello on the grants.signer row" };
  }
  return { id: ID, label: LABEL, status: "ok", detail: `level 2, garm: your ${signing.kind} key signs every grant; orch grant test checks it` };
}

// How this host approves grants, for the human to see in orch doctor. Not chosen is a warning:
// no grant is approved until the human chooses.
import type { OrchDir } from "../../../types/core.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import { hereSigning } from "../guard.ts";

const ID = "grant-signing";
const LABEL = "Grant signing";

export function checkGrantSigning(orchDir: OrchDir): CheckResult {
  const signing = hereSigning(orchDir);
  if (signing === null) {
    return { id: ID, label: LABEL, status: "warn", detail: "not chosen: no grant can be approved. Choose in orch settings, on the grants.signer row" };
  }
  if (signing.kind === "off") {
    return { id: ID, label: LABEL, status: "ok", detail: "off by your choice: answering orch grant in a terminal approves a grant" };
  }
  return { id: ID, label: LABEL, status: "ok", detail: `your ${signing.kind} key signs every grant; orch grant test checks it` };
}

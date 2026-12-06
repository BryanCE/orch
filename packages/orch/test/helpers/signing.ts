// How a test's store approves grants. Until a test chooses, no grant is approved, as in orchd.
import { hostIdentity } from "../../src/hosts/identity.ts";
import { ensureHost } from "../../src/store/agent-rows.ts";
import { putGrantSigning } from "../../src/store/grant-signer-rows.ts";
import type { OrchDir } from "../../src/types/core.ts";
import type { GrantSigning } from "../../src/types/store.ts";

/** Make `signing` how this host approves grants in `dir`'s store. */
export function chooseSigning(dir: OrchDir, signing: GrantSigning): void {
  ensureHost(dir, hostIdentity(), Date.now());
  putGrantSigning(dir, hostIdentity().id, signing);
}

/** Signing off by the human's choice: a terminal's answer approves a grant. */
export function signingOff(dir: OrchDir): void {
  chooseSigning(dir, { kind: "off", chosenAt: 1 });
}

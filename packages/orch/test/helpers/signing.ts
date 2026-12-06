// How a test's orch-guard approves grants, and a key that signs as the human's. Until a test
// chooses, no grant is approved, as in orchd.
import { createHash, generateKeyPairSync, sign, type KeyObject } from "node:crypto";
import { guardOf, type Guard } from "../../src/daemon/server/guard.ts";
import { SETTINGS_DEFAULTS } from "../../src/settings/schema.ts";
import type { OrchDir } from "../../src/types/core.ts";
import type { EnrolledKey, GrantAction, SignerKind } from "../../src/types/store.ts";

/** The grant system for a test's orch dir, with the default settings. */
export function testGuard(dir: OrchDir): Guard {
  return guardOf(dir, SETTINGS_DEFAULTS.grants);
}

/** Make `to` how grants are approved in `dir`, from not chosen or off, where no signature is asked. */
export function chooseSigning(dir: OrchDir, to: SignerKind | "off", key: EnrolledKey | null): void {
  const step = testGuard(dir).setSigning(to, key);
  if (step.state !== "set") throw new Error(`orch-guard did not set ${to}: ${step.state}`);
}

/** Signing off by the human's choice: a terminal's answer approves a grant. */
export function signingOff(dir: OrchDir): void {
  chooseSigning(dir, "off", null);
}

/** A P-256 key that signs as the human's: its enrolled public half, and its private half. */
export interface HumanKey {
  readonly enrolled: EnrolledKey;
  readonly privateKey: KeyObject;
}

export function humanKey(): HumanKey {
  const { publicKey, privateKey } = generateKeyPairSync("ec", { namedCurve: "P-256" });
  const der = publicKey.export({ type: "spki", format: "der" });
  return { enrolled: { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: der.toString("base64"), always_verified: true }, privateKey };
}

/** Sign the orch-guard consent message for a challenge, in hex. */
export function signChallenge(key: HumanKey, nonce: string, action: GrantAction | { readonly kind: string; readonly params: Readonly<Record<string, string>> }): string {
  const fields = Object.keys(action.params).sort().map((name) => [name, action.params[name]]);
  const digest = createHash("sha256").update(JSON.stringify([action.kind, fields])).digest();
  const message = Buffer.concat([Buffer.from("orch-guard consent\0"), Buffer.from(nonce, "hex"), digest]);
  return sign("sha256", message, key.privateKey).toString("hex");
}

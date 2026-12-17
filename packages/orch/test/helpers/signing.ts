// How a test approves grants, and a key that signs as the human's. Until a test chooses, no grant
// is approved, as in orchd.
import { createHash, generateKeyPairSync, sign, type KeyObject } from "node:crypto";
import { guardOf } from "../../src/grants/registry.ts";
import type { Guard } from "../../src/types/grants.ts";
import { SETTINGS_DEFAULTS } from "../../src/settings/schema.ts";
import type { OrchDir } from "../../src/types/core.ts";
import type { GrantAction, SigningChoice } from "../../src/types/store.ts";
import type { EnrolledKey } from "../../src/protocol/shapes/grants.ts";

/** The grant system for a test's orch dir, with the default settings. */
export function testGuard(dir: OrchDir): Guard {
  return guardOf(dir, SETTINGS_DEFAULTS.grants, (name) => process.env[name], () => ({ ...process.env }));
}

/** Make `to` how grants are approved in `dir`, from not chosen or orch's own grants, where no
 *  signature is asked. */
export function chooseSigning(dir: OrchDir, to: SigningChoice, key: EnrolledKey | null): void {
  const step = testGuard(dir).setSigning(to, key);
  if (step.state !== "set") throw new Error(`${to} was not set: ${step.state}`);
}

/** orch's own grants, by the human's choice: their answer approves a grant. */
export function chooseOrchGrants(dir: OrchDir): void {
  chooseSigning(dir, "orch", null);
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

/** Sign the garm consent message for a challenge, in hex. */
export function signChallenge(key: HumanKey, nonce: string, action: GrantAction | { readonly kind: string; readonly params: Readonly<Record<string, string>> }): string {
  const fields = Object.keys(action.params).sort().map((name) => [name, action.params[name]]);
  const digest = createHash("sha256").update(JSON.stringify([action.kind, fields])).digest();
  const message = Buffer.concat([Buffer.from("garm consent\0"), Buffer.from(nonce, "hex"), digest]);
  return sign("sha256", message, key.privateKey).toString("hex");
}

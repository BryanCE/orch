// How one host's human approves grants: signing off by choice, or the public key orch-guard
// enrolled. orchd reads it to check a signature and writes it when the human chooses. No row means
// the human has not chosen, and no grant is approved.
import { eq } from "drizzle-orm";
import { grantSigners } from "../db/schema.ts";
import type { OrchDir } from "../types/core.ts";
import type { HostId } from "../types/host.ts";
import { KEY_ALGORITHMS, SIGNER_KINDS, type GrantSigning, type KeyAlgorithm, type SignerKind } from "../types/store.ts";
import { orm } from "./connection.ts";

function isSignerKind(value: string): value is SignerKind {
  return SIGNER_KINDS.some((kind) => kind === value);
}

function isKeyAlgorithm(value: string | null): value is KeyAlgorithm {
  return KEY_ALGORITHMS.some((algorithm) => algorithm === value);
}

/** How `host`'s human approves grants, or null when the human has not chosen. */
export function grantSigning(orchDir: OrchDir, host: HostId): GrantSigning | null {
  const row = orm(orchDir).select().from(grantSigners).where(eq(grantSigners.hostId, host)).get();
  if (row === undefined) return null;
  if (row.kind === "off") return { kind: "off", chosenAt: row.chosenAt };
  const { keyName, signer, publicKey, alwaysVerified, algorithm } = row;
  if (!isSignerKind(row.kind) || !isKeyAlgorithm(algorithm) || keyName === null || signer === null || publicKey === null || alwaysVerified === null) {
    throw new Error(`grant_signers holds a malformed row for ${host}`);
  }
  return {
    kind: row.kind,
    keyName,
    key: { signer, algorithm, public_key: publicKey, always_verified: alwaysVerified === 1 },
    chosenAt: row.chosenAt,
  };
}

/** Make `signing` how `host`'s human approves grants, replacing any choice before it. */
export function putGrantSigning(orchDir: OrchDir, host: HostId, signing: GrantSigning): void {
  const values = signing.kind === "off"
    ? { kind: signing.kind, keyName: null, signer: null, algorithm: null, publicKey: null, alwaysVerified: null, chosenAt: signing.chosenAt }
    : {
      kind: signing.kind,
      keyName: signing.keyName,
      signer: signing.key.signer,
      algorithm: signing.key.algorithm,
      publicKey: signing.key.public_key,
      alwaysVerified: signing.key.always_verified ? 1 : 0,
      chosenAt: signing.chosenAt,
    };
  orm(orchDir).insert(grantSigners).values({ hostId: host, ...values }).onConflictDoUpdate({ target: grantSigners.hostId, set: values }).run();
}

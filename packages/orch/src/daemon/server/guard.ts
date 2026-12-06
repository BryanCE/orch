// orchd's bridge to orch-guard, the grant signer orch ships. orchd never holds a PIN or a private
// key: it hands orch-guard the human's public key, a challenge and a signature, and orch-guard's
// verifier (held to packages/guard/laws/Consent.bend) answers.
import { spawnSync } from "node:child_process";
import { z } from "zod";
import { guardBinary } from "../../guard-binary.ts";
import { hostIdentity } from "../../hosts/identity.ts";
import { actionDigest, mintGrantProof, type GrantChallenge, type GrantProof } from "../../store/grant-rows.ts";
import { grantSigning } from "../../store/grant-signer-rows.ts";
import { GUARD_REFUSALS, type GuardVerdict } from "../../policy/grant-gate.ts";
import type { OrchDir } from "../../types/core.ts";
import type { GrantSettings } from "../../types/settings.ts";
import type { EnrolledKey, GrantSigner, GrantSigning } from "../../types/store.ts";

const VERDICT = z.union([
  z.strictObject({ consented: z.string() }),
  z.strictObject({ refused: z.enum(GUARD_REFUSALS) }),
]);

/** What orch-guard judges: the human's key, the challenge issued under the presented nonce (null
 *  when none was), the nonce and digest the signature claims, the signature, whether the nonce is
 *  spent, and now. */
export interface GuardQuestion {
  readonly key: EnrolledKey;
  readonly challenge: Pick<GrantChallenge, "nonce" | "digest" | "expiresAt"> | null;
  readonly nonce: string;
  readonly digest: string;
  readonly signature: string;
  readonly spent: boolean;
  readonly now: number;
}

/** How this host's human chose to approve grants, or null when the human has not chosen. */
export function hereSigning(orchDir: OrchDir): GrantSigning | null {
  return grantSigning(orchDir, hostIdentity().id);
}

/** The signer this host's human set, or null when signing is off or not chosen. */
export function hereSigner(orchDir: OrchDir): GrantSigner | null {
  const signing = hereSigning(orchDir);
  return signing === null || signing.kind === "off" ? null : signing;
}

/** orch-guard's verdict, from `orch-guard verify`. Throws when orch-guard cannot answer. */
export function verifyWithGuard(settings: GrantSettings, question: GuardQuestion): GuardVerdict {
  const input = JSON.stringify({
    key: question.key,
    challenge: question.challenge === null ? null : { nonce: question.challenge.nonce, digest: question.challenge.digest, expires: question.challenge.expiresAt },
    nonce: question.nonce,
    digest: question.digest,
    signature: question.signature,
    spent: question.spent,
    now: question.now,
  });
  const binary = guardBinary();
  const run = spawnSync(binary, ["verify"], { input, encoding: "utf8", timeout: settings.verify_timeout_ms });
  if (run.error !== undefined) throw new Error(`orchd cannot run ${binary} to check the signature: ${run.error.message}`);
  if (run.status !== 0) throw new Error(`orch-guard verify failed: ${run.stderr.trim()}`);
  const parsed = VERDICT.safeParse(JSON.parse(run.stdout));
  if (!parsed.success) throw new Error(`orch-guard verify sent no verdict: ${run.stdout.trim()}`);
  return parsed.data;
}

/** The proof an approval must pass to be admitted or spent. Fails closed: until the human chooses
 *  how grants are approved, nothing is admitted. With signing off by the human's choice, a
 *  terminal's answer stands. With a signer set, the approval's stored signature must verify again
 *  against that signer's key, for exactly the action at hand and before the approval expires; a row
 *  nobody signed, or orch-guard unable to answer, admits nothing. */
export function grantProof(orchDir: OrchDir, settings: GrantSettings): GrantProof {
  return mintGrantProof((grant, action) => {
    const signer = hereSigning(orchDir);
    if (signer === null) return false;
    if (signer.kind === "off") return true;
    if (grant.proof === null) return false;
    const digest = actionDigest(action);
    try {
      const verdict = verifyWithGuard(settings, {
        key: signer.key,
        challenge: { nonce: grant.proof.nonce, digest, expiresAt: grant.expiresAt },
        nonce: grant.proof.nonce,
        digest,
        signature: grant.proof.signature,
        spent: false,
        now: Date.now(),
      });
      return "consented" in verdict && verdict.consented === digest;
    } catch {
      return false;
    }
  });
}

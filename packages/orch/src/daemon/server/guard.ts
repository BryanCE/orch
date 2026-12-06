// orchd's bridge to orch-guard. orchd never holds a PIN or a key: it hands orch-guard a challenge
// and a signature, and orch-guard's verifier (held to packages/guard/laws/Consent.bend) answers.
import { spawnSync } from "node:child_process";
import { z } from "zod";
import { actionDigest, type GrantChallenge, type GrantProof } from "../../store/grant-rows.ts";
import { GUARD_REFUSALS, type GuardVerdict } from "../../policy/grant-gate.ts";
import type { GrantSettings } from "../../types/settings.ts";

const VERDICT = z.union([
  z.strictObject({ consented: z.string() }),
  z.strictObject({ refused: z.enum(GUARD_REFUSALS) }),
]);

/** What orch-guard judges: the challenge issued under the presented nonce (null when none was),
 *  the nonce and digest the signature claims, the signature, whether the nonce is spent, and now. */
export interface GuardQuestion {
  readonly challenge: Pick<GrantChallenge, "nonce" | "digest" | "expiresAt"> | null;
  readonly nonce: string;
  readonly digest: string;
  readonly signature: string;
  readonly spent: boolean;
  readonly now: number;
}

/** orch-guard's verdict, from `<guard_command> verify`. Throws when orch-guard cannot answer. */
export function verifyWithGuard(settings: GrantSettings, question: GuardQuestion): GuardVerdict {
  const input = JSON.stringify({
    challenge: question.challenge === null ? null : { nonce: question.challenge.nonce, digest: question.challenge.digest, expires: question.challenge.expiresAt },
    nonce: question.nonce,
    digest: question.digest,
    signature: question.signature,
    spent: question.spent,
    now: question.now,
  });
  const run = spawnSync(settings.guard_command, ["verify"], { input, encoding: "utf8", timeout: settings.verify_timeout_ms });
  if (run.error !== undefined) throw new Error(`orchd cannot run ${settings.guard_command} to check the signature: ${run.error.message}`);
  if (run.status !== 0) throw new Error(`${settings.guard_command} verify failed: ${run.stderr.trim()}`);
  const parsed = VERDICT.safeParse(JSON.parse(run.stdout));
  if (!parsed.success) throw new Error(`${settings.guard_command} verify sent no verdict: ${run.stdout.trim()}`);
  return parsed.data;
}

/** The proof an approval must pass to be admitted or spent. With signatures required, its stored
 *  signature must verify again, for exactly the action at hand and before the approval expires; a
 *  row nobody signed, or orch-guard unable to answer, admits nothing. */
export function grantProof(settings: GrantSettings): GrantProof {
  return (grant, action) => {
    if (!settings.require_signature) return true;
    if (grant.proof === null) return false;
    const digest = actionDigest(action);
    try {
      const verdict = verifyWithGuard(settings, {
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
  };
}

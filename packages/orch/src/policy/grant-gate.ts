/** Who may approve a grant, as packages/guard/laws/Consent.bend's `decide_grant` decides it, and
 *  orch-guard's verdict on a signature. laws/SignedGrantsLaws.bend holds `grantAllowed` to the model. */

/** Why orch-guard refused a signature: Consent.bend's refusals. */
export const GUARD_REFUSALS = ["unissued", "replay", "expired", "other-action", "other-key", "unverified"] as const;
export type GuardRefusal = (typeof GUARD_REFUSALS)[number];

/** orch-guard's verdict on one signature: the human's consent to one action digest, or a refusal. */
export type GuardVerdict = { readonly consented: string } | { readonly refused: GuardRefusal };

/** The verdict when no signature was presented at all. */
export const NO_CONSENT: GuardVerdict = { refused: "unissued" };

/** Whether a grant of the action with `digest` is let through. With signatures required, it takes
 *  the human (the operator) and the human's consent to exactly this digest. Otherwise the operator
 *  decides, as `orch grant` in a terminal always has. */
export function grantAllowed(required: boolean, operator: boolean, verdict: GuardVerdict, digest: string): boolean {
  if (!required) return operator;
  return operator && "consented" in verdict && verdict.consented === digest;
}

/** What a refusal means, for the human reading it. */
export function refusalReason(refusal: GuardRefusal): string {
  const reasons: Record<GuardRefusal, string> = {
    unissued: "orchd never issued that challenge for this request",
    replay: "that signature was already used",
    expired: "the challenge timed out: run orch-guard grant again",
    "other-action": "the signature is for a different action",
    "other-key": "the signature is not from the enrolled key",
    unverified: "the key did not verify it was you",
  };
  return reasons[refusal];
}

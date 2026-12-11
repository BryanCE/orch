// orch's grants port: what any grant layer answers. orch's own grants (src/grants/orch/) and garm
// (src/grants/garm/) each implement it; src/grants/registry.ts picks one from the human's choice.
import type { GrantAction, GrantSigner, GrantSigning, SignerKind, SigningChoice } from "./store.ts";
import type { EnrolledKey, GrantRequest } from "../protocol/shapes/grants.ts";

/** A challenge for the human's signer: the nonce and the exact action it signs, when the challenge
 *  expires, and the signer that signs it. */
export interface GuardChallenge {
  readonly nonce: string;
  readonly action: { readonly kind: string; readonly params: Readonly<Record<string, string>> };
  readonly expiresAt: number;
  readonly signer: { readonly kind: SignerKind; readonly keyName: string };
}

/** One step of choosing how grants are approved: the request the current signer must sign first,
 *  the key name a new signer enrolls under, or the choice made. */
export type SigningStep =
  | { readonly state: "needs-approval"; readonly requestId: string }
  | { readonly state: "ready"; readonly keyName: string }
  | { readonly state: "set"; readonly signing: GrantSigning };

/** Whether an action may go ahead now, or the request a human answers to let it. */
export type GateVerdict = { readonly granted: true } | { readonly granted: false; readonly requestId: string };

/** The grants one layer holds: every Guard method but choosing the layer. */
export type GrantLayerGuard = Omit<Guard, "setSigning">;

/** orch's grant system for one orch dir: ask it anything about a grant. A refusal throws a
 *  GuardRefusal. */
export interface Guard {
  /** How the human chose to approve grants, or null until they choose. */
  signing(): GrantSigning | null;
  /** The signer the human set in garm, or null when orch's own grants approve or none is chosen. */
  signer(): GrantSigner | null;
  /** Every request of orch's awaiting the human, newest first. */
  pending(): GrantRequest[];
  /** Ask the human for `action` on behalf of `by`; with `reuse`, the request already pending for
   *  exactly this action is the answer. */
  request(action: GrantAction, by: string | null, reuse: boolean): GrantRequest;
  /** Whether an approval of exactly `action` passes now, or the request a human answers for it.
   *  Spends nothing. */
  gate(action: GrantAction, by: string | null): GateVerdict;
  /** Use the approval of exactly `action` once, on behalf of `by`. False when none passes. */
  spend(action: GrantAction, by: string | null): boolean;
  /** Approve request `id` with the human's answer, which only orch's own grants take. Returns when
   *  the approval expires. */
  approve(id: string): number;
  deny(id: string): void;
  challenge(id: string): GuardChallenge;
  /** Approve request `id` with the signer's signature over the challenge `nonce`; garm checks
   *  it. Returns when the approval expires. */
  approveSigned(id: string, nonce: string, signature: string): number;
  /** One step of making `to` how grants are approved, with the new signer's key once enrolled.
   *  Leaving a garm signer for orch's own grants takes that signer's signature first. */
  setSigning(to: SigningChoice, key: EnrolledKey | null): SigningStep;
}


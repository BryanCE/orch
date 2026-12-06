// orchd's client of orch-guard, orch's grant system. orch-guard keeps every request, approval and
// spend, and the human's choice of how grants are approved, in its own history; orchd asks it one
// call at a time and keeps none of it (guard/DESIGN.md). This is the boundary: orch-guard's answers
// are parsed here, once, into orch's own types, and nothing past this module sees its wire shape.
import { spawnSync } from "node:child_process";
import { z } from "zod";
import { guardBinary, guardEnv } from "../../guard-binary.ts";
import { isGrantKind } from "../../policy/grant-sentence.ts";
import type { OrchDir } from "../../types/core.ts";
import type { GrantSettings } from "../../types/settings.ts";
import { KEY_ALGORITHMS, SIGNER_KINDS, type EnrolledKey, type GrantAction, type GrantRequest, type GrantSigner, type GrantSigning, type SignerKind } from "../../types/store.ts";

/** Why orch-guard refuses a call: `Refused::code` in packages/guard/src/grants.rs. */
export const GUARD_REFUSAL_CODES = ["unknown", "duplicate", "decided", "not-chosen", "signature-required", "signing-off", "consent", "not-approved", "signing-locked"] as const;
export type GuardRefusalCode = (typeof GUARD_REFUSAL_CODES)[number];

/** A call orch-guard refused: its code, and its reason as the message. */
export class GuardRefusal extends Error {
  constructor(readonly code: GuardRefusalCode, message: string) {
    super(message);
  }
}

const ACTION = z.object({ kind: z.string(), params: z.record(z.string(), z.string()) });
const REQUEST = z.object({ id: z.string(), action: ACTION, by: z.string().nullable(), at: z.number() });
const KEY = z.object({ signer: z.string(), algorithm: z.enum(KEY_ALGORITHMS), public_key: z.string(), always_verified: z.boolean() }) satisfies z.ZodType<EnrolledKey>;
const SIGNING = z.discriminatedUnion("state", [
  z.object({ state: z.literal("off") }),
  z.object({ state: z.literal("signer"), signer: z.enum(SIGNER_KINDS), key_name: z.string(), key: KEY }),
]);
const ANSWER = z.union([
  z.object({ ok: z.unknown() }),
  z.object({ refused: z.object({ code: z.enum(GUARD_REFUSAL_CODES), message: z.string() }) }),
]);

const STATE = z.object({ signing: SIGNING.nullable() });
const PENDING = z.object({ requests: z.array(REQUEST) });
const ASKED = z.object({ request: REQUEST, new: z.boolean() });
const DECIDED = z.object({ id: z.string(), expires: z.number() });
const DENIED = z.object({ id: z.string() });
const CHALLENGE = z.object({ id: z.string(), nonce: z.string(), action: ACTION, expires: z.number(), signer: z.object({ signer: z.enum(SIGNER_KINDS), key_name: z.string() }) });
const ADMIT = z.object({ granted: z.boolean() });
const SPEND = z.object({ spent: z.boolean() });
const SET_SIGNING = z.discriminatedUnion("state", [
  z.object({ state: z.literal("needs-approval"), id: z.string() }),
  z.object({ state: z.literal("ready"), key_name: z.string() }),
  z.object({ state: z.literal("set"), signing: SIGNING }),
]);

/** One call to orch-guard, its answer parsed by `shape`. Throws a GuardRefusal when it refuses, and
 *  an Error when it cannot answer. */
function call<T>(orchDir: OrchDir, settings: GrantSettings, body: Readonly<Record<string, unknown>>, shape: z.ZodType<T>): T {
  const binary = guardBinary();
  const run = spawnSync(binary, ["call"], { input: JSON.stringify(body), encoding: "utf8", env: guardEnv(orchDir), timeout: settings.call_timeout_ms });
  if (run.error !== undefined) throw new Error(`orchd cannot run orch-guard at ${binary}: ${run.error.message}`);
  if (run.status !== 0) throw new Error(`orch-guard failed: ${run.stderr.trim()}`);
  const answer = ANSWER.parse(JSON.parse(run.stdout));
  if ("refused" in answer) throw new GuardRefusal(answer.refused.code, answer.refused.message);
  return shape.parse(answer.ok);
}

function signingOf(signing: z.infer<typeof SIGNING>): GrantSigning {
  return signing.state === "off" ? { kind: "off" } : { kind: signing.signer, keyName: signing.key_name, key: signing.key };
}

/** A request orch-guard holds, as orch reads it; null for an action of a kind orch does not ask. */
function requestOf(request: z.infer<typeof REQUEST>): GrantRequest | null {
  const kind = request.action.kind;
  if (!isGrantKind(kind)) return null;
  return { id: request.id, kind, params: request.action.params, requestedBy: request.by, requestedAt: request.at };
}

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

/** orch's grant system, for one orch dir. Every method is one question to orch-guard, which holds
 *  the answer; a refusal throws a GuardRefusal. */
export interface Guard {
  /** How the human chose to approve grants, or null until they choose. */
  signing(): GrantSigning | null;
  /** The signer the human set, or null when signing is off or not chosen. */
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
  /** Approve request `id` with a terminal's answer, which only signing off takes. Returns when the
   *  approval expires. */
  approve(id: string): number;
  deny(id: string): void;
  challenge(id: string): GuardChallenge;
  /** Approve request `id` with the signer's signature over the challenge `nonce`; orch-guard checks
   *  it. Returns when the approval expires. */
  approveSigned(id: string, nonce: string, signature: string): number;
  /** One step of making `to` how grants are approved, with the new signer's key once enrolled. */
  setSigning(to: SignerKind | "off", key: EnrolledKey | null): SigningStep;
}

/** The grant system for `orchDir`, asking orch-guard with `settings`. */
export function guardOf(orchDir: OrchDir, settings: GrantSettings): Guard {
  const ask = <T>(body: Readonly<Record<string, unknown>>, shape: z.ZodType<T>): T => call(orchDir, settings, body, shape);
  const signing = (): GrantSigning | null => {
    const state = ask({ op: "state" }, STATE).signing;
    return state === null ? null : signingOf(state);
  };
  const request = (action: GrantAction, by: string | null, reuse: boolean): GrantRequest => {
    const asked = ask({ op: "request", action, by, reuse }, ASKED).request;
    return { id: asked.id, kind: action.kind, params: asked.action.params, requestedBy: asked.by, requestedAt: asked.at };
  };
  return {
    signing,
    signer: () => {
      const chosen = signing();
      return chosen === null || chosen.kind === "off" ? null : chosen;
    },
    pending: () => ask({ op: "pending" }, PENDING).requests.map(requestOf).filter((pending) => pending !== null),
    request,
    gate: (action, by) => ask({ op: "admit", action }, ADMIT).granted ? { granted: true } : { granted: false, requestId: request(action, by, true).id },
    spend: (action, by) => ask({ op: "spend", action, by }, SPEND).spent,
    approve: (id) => ask({ op: "approve", id, ttl_ms: settings.approval_ttl_ms }, DECIDED).expires,
    deny: (id) => {
      ask({ op: "deny", id }, DENIED);
    },
    challenge: (id) => {
      const challenge = ask({ op: "challenge", id, ttl_ms: settings.challenge_ttl_ms }, CHALLENGE);
      return { nonce: challenge.nonce, action: challenge.action, expiresAt: challenge.expires, signer: { kind: challenge.signer.signer, keyName: challenge.signer.key_name } };
    },
    approveSigned: (id, nonce, signature) => ask({ op: "approve-signed", id, nonce, signature, ttl_ms: settings.approval_ttl_ms }, DECIDED).expires,
    setSigning: (to, key) => {
      const step = ask({ op: "set-signing", to, key_name: settings.key_name, key }, SET_SIGNING);
      if (step.state === "needs-approval") return { state: "needs-approval", requestId: step.id };
      if (step.state === "ready") return { state: "ready", keyName: step.key_name };
      return { state: "set", signing: signingOf(step.signing) };
    },
  };
}

// garm, level 2: a separate program that holds the signer and every grant. orch reaches it only
// through its JSON protocol (`garm call`), parsed here, once, into orch's own types; nothing past
// this module sees garm's wire shape.
import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import { z } from "zod";
import { isGrantKind } from "../../policy/grant-sentence.ts";
import type { OrchDir } from "../../types/core.ts";
import type { GrantLayerGuard } from "../../types/grants.ts";
import type { GrantSettings } from "../../types/settings.ts";
import { KEY_ALGORITHMS, SIGNER_KINDS, type EnrolledKey, type GrantAction, type GrantRequest, type GrantSigner, type SignerKind } from "../../types/store.ts";
import { GUARD_REFUSAL_CODES, GuardRefusal } from "../refusal.ts";
import { garmBinary, garmEnv } from "./binary.ts";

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

/** One call to garm, its answer parsed by `shape`. Throws a GuardRefusal when it refuses, and
 *  an Error when it cannot answer. */
function call<T>(orchDir: OrchDir, settings: GrantSettings, body: Readonly<Record<string, unknown>>, shape: z.ZodType<T>): T {
  const binary = garmBinary();
  const run = spawnSync(binary, ["call"], { input: JSON.stringify(body), encoding: "utf8", env: garmEnv(orchDir), timeout: settings.call_timeout_ms });
  if (run.error !== undefined) throw new Error(`orchd cannot run garm at ${binary}: ${run.error.message}`);
  if (run.status !== 0) throw new Error(`garm failed: ${run.stderr.trim()}`);
  const answer = ANSWER.parse(JSON.parse(run.stdout));
  if ("refused" in answer) throw new GuardRefusal(answer.refused.code, answer.refused.message);
  return shape.parse(answer.ok);
}

/** How garm itself approves grants: off, where a plain answer approves, or a signer. */
type GarmSigning = { readonly kind: "off" } | GrantSigner;

function signingOf(signing: z.infer<typeof SIGNING>): GarmSigning {
  return signing.state === "off" ? { kind: "off" } : { kind: signing.signer, keyName: signing.key_name, key: signing.key };
}

/** A request garm holds, as orch reads it; null for an action of a kind orch does not ask. */
function requestOf(request: z.infer<typeof REQUEST>): GrantRequest | null {
  const kind = request.action.kind;
  if (!isGrantKind(kind)) return null;
  return { id: request.id, kind, params: request.action.params, requestedBy: request.by, requestedAt: request.at };
}

/** garm as orch reaches it: its calls, and garm's own off-or-signer state. */
export interface Garm extends Omit<GrantLayerGuard, "signing" | "signer"> {
  signing(): GarmSigning | null;
  setSigning(to: SignerKind | "off", key: EnrolledKey | null): { readonly state: "needs-approval"; readonly requestId: string } | { readonly state: "ready"; readonly keyName: string } | { readonly state: "set"; readonly signing: GarmSigning };
}

export function garmOf(orchDir: OrchDir, settings: GrantSettings): Garm {
  const ask = <T>(body: Readonly<Record<string, unknown>>, shape: z.ZodType<T>): T => call(orchDir, settings, body, shape);
  const request = (action: GrantAction, by: string | null, reuse: boolean): GrantRequest => {
    const asked = ask({ op: "request", action, by, reuse }, ASKED).request;
    return { id: asked.id, kind: action.kind, params: asked.action.params, requestedBy: asked.by, requestedAt: asked.at };
  };
  return {
    signing: () => {
      const state = ask({ op: "state" }, STATE).signing;
      return state === null ? null : signingOf(state);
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

/** The signer garm holds, or null when it holds none. When the human chose orch's own grants and
 *  no garm is installed, there is nothing to ask; when they chose garm, an unreachable garm throws. */
export function heldSigner(garm: Garm, chosenGarm: boolean): GrantSigner | null {
  if (!chosenGarm && !existsSync(garmBinary())) return null;
  const signing = garm.signing();
  return signing === null || signing.kind === "off" ? null : signing;
}

/** garm's grants, while it holds `signer`. */
export function garmLayer(garm: Garm, signer: GrantSigner): GrantLayerGuard {
  return { ...garm, signing: () => signer, signer: () => signer };
}


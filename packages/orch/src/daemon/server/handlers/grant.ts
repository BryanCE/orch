// The human's decisions on grants. The grant layer the human chose (src/grants/) holds every request
// and approval and decides what approves one; these handlers add who may decide: only the operator,
// the human's own terminal (laws/Operator.bend). Until the human chooses how grants are approved, none is; with
// orch's own grants, the operator's answer approves; with a garm signer, only its signature does.
import type { OrchDir } from "../../../types/core.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { GrantRequest } from "../../../protocol/shapes/grants.ts";
import type { Machine } from "../../../machine.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import { guardOf } from "../../../grants/registry.ts";
import { GuardRefusal } from "../../../grants/refusal.ts";
import type { Guard } from "../../../types/grants.ts";

export function listGrants(directory: OrchDir, settings: GrantSettings, getenv: Machine["getenv"], environ: Machine["environ"]): GrantRequest[] {
  return guardOf(directory, settings, getenv, environ).pending();
}

function pending(guard: Guard, target: string): GrantRequest {
  const request = guard.pending().find((waiting) => waiting.id === target);
  if (request === undefined) throw new Error(`no pending request ${target}; 'orch grant list' shows what is waiting.`);
  return request;
}

export function notTheHuman(id: string): Error {
  return new Error(`only the human decides grant ${id}: run it in your own terminal, never from an agent.`);
}

/** No choice of how grants are approved: none is, until the human makes one. */
function notChosen(id: string): Error {
  return new Error(`grant ${id} cannot be approved: choose how grants are approved first, in orch settings on the grants.signer row.`);
}

/** The pending request `target`, when the caller is the operator. */
function operatorsRequest(guard: Guard, target: string, actorIsOperator: boolean | undefined): GrantRequest {
  const request = pending(guard, target);
  if (actorIsOperator !== true) throw notTheHuman(request.id);
  return request;
}

function operatorGrant(directory: OrchDir, settings: GrantSettings, target: string, actorIsOperator: boolean | undefined, getenv: Machine["getenv"], environ: Machine["environ"]): { readonly guard: Guard; readonly request: GrantRequest } {
  const guard = guardOf(directory, settings, getenv, environ);
  return { guard, request: operatorsRequest(guard, target, actorIsOperator) };
}

export function decideGrant(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant">, getenv: Machine["getenv"], environ: Machine["environ"]): ResultOf<"grant"> {
  const guard = guardOf(directory, settings, getenv, environ);
  const request = pending(guard, params.target);
  const operator = params.actorIsOperator === true;
  if (params.decision === "deny") {
    if (!operator) throw notTheHuman(request.id);
    guard.deny(request.id);
    return { id: request.id, decision: "deny", expiresAt: null };
  }
  if (!operator) throw notTheHuman(request.id);
  return { id: request.id, decision: "approve", expiresAt: approveFor(guard, request.id, request.id) };
}

/** What a challenge or signed approval refused by garm means for grant `id`. */
function signingRefused(error: unknown, id: string): unknown {
  if (!(error instanceof GuardRefusal)) return error;
  if (error.code === "not-chosen") return notChosen(id);
  if (error.code === "signing-off") return new Error(`grant ${id} takes no signature under orch's own grants. Approve it with orch grant ${id}.`);
  return new Error(`grant ${id} is not approved: ${error.message}.`);
}

/** Approve request `id` with the human's answer; a refusal names `shown`, the id the human typed. */
export function approveFor(guard: Guard, id: string, shown: string): number {
  try {
    return guard.approve(id);
  } catch (error: unknown) {
    if (error instanceof GuardRefusal && error.code === "signature-required") {
      throw new Error(`approving grant ${shown} takes your signature: run 'orch grant ${shown}' in your own terminal.`);
    }
    throw signingRefused(error, shown);
  }
}

/** The challenge for request `id`, answered as `shown`, the id the human typed. */
export function challengeFor(guard: Guard, id: string, shown: string): ResultOf<"grant-challenge"> {
  try {
    return { ...guard.challenge(id), id: shown };
  } catch (error: unknown) {
    throw signingRefused(error, shown);
  }
}

/** Approve request `id` with the signer's signature; a refusal names `shown`. */
export function approveSignedFor(guard: Guard, id: string, shown: string, nonce: string, signature: string): number {
  try {
    return guard.approveSigned(id, nonce, signature);
  } catch (error: unknown) {
    throw signingRefused(error, shown);
  }
}

/** Issue the challenge the human signs with garm to approve one pending request, and name
 *  the signer that signs it. */
export function challengeGrant(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-challenge">, getenv: Machine["getenv"], environ: Machine["environ"]): ResultOf<"grant-challenge"> {
  const { guard, request } = operatorGrant(directory, settings, params.target, params.actorIsOperator, getenv, environ);
  return challengeFor(guard, request.id, request.id);
}

/** Approve a request with the human's signature over its challenge; garm records it only
 *  when the signer's key consented to exactly this action, unanswered and in time. */
export function approveSignedGrantRpc(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signed">, getenv: Machine["getenv"], environ: Machine["environ"]): ResultOf<"grant-signed"> {
  const { guard, request } = operatorGrant(directory, settings, params.target, params.actorIsOperator, getenv, environ);
  return { id: request.id, expiresAt: approveSignedFor(guard, request.id, request.id, params.nonce, params.signature) };
}

// The human's decisions on grants. The grant layer the human chose (src/grants/) holds every request
// and approval and decides what approves one; these handlers add who may decide: only the operator,
// the human's own terminal (laws/Operator.bend). Until the human chooses how grants are approved, none is; with
// orch's own grants, the operator's answer approves; with a garm signer, only its signature does.
import type { OrchDir } from "../../../types/core.ts";
import type { ParamsOf, ResultOf } from "../../client/protocol.ts";
import type { GrantRequest } from "../../../types/store.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import { guardOf } from "../../../grants/registry.ts";
import { GuardRefusal } from "../../../grants/refusal.ts";
import type { Guard } from "../../../types/grants.ts";

export function listGrants(directory: OrchDir, settings: GrantSettings): ResultOf<"grants"> {
  return { requests: guardOf(directory, settings).pending() };
}

function pending(guard: Guard, target: string): GrantRequest {
  const request = guard.pending().find((waiting) => waiting.id === target);
  if (request === undefined) throw new Error(`no pending request ${target}; 'orch grant list' shows what is waiting.`);
  return request;
}

function notTheHuman(id: string): Error {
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

export function decideGrant(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant">): ResultOf<"grant"> {
  const guard = guardOf(directory, settings);
  const request = pending(guard, params.target);
  const operator = params.actorIsOperator === true;
  if (params.decision === "deny") {
    if (!operator) throw notTheHuman(request.id);
    guard.deny(request.id);
    return { id: request.id, decision: "deny", expiresAt: null };
  }
  if (!operator) throw notTheHuman(request.id);
  try {
    return { id: request.id, decision: "approve", expiresAt: guard.approve(request.id) };
  } catch (error) {
    if (error instanceof GuardRefusal && error.code === "signature-required") {
      throw new Error(`approving grant ${request.id} takes your signature: run 'orch grant ${request.id}' in your own terminal.`);
    }
    throw signingRefused(error, request.id);
  }
}

/** What a challenge or signed approval refused by garm means for grant `id`. */
function signingRefused(error: unknown, id: string): unknown {
  if (!(error instanceof GuardRefusal)) return error;
  if (error.code === "not-chosen") return notChosen(id);
  if (error.code === "signing-off") return new Error(`grant ${id} takes no signature under orch's own grants. Approve it with orch grant ${id}.`);
  return new Error(`grant ${id} is not approved: ${error.message}.`);
}

/** Issue the challenge the human signs with garm to approve one pending request, and name
 *  the signer that signs it. */
export function challengeGrant(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-challenge">): ResultOf<"grant-challenge"> {
  const guard = guardOf(directory, settings);
  const request = operatorsRequest(guard, params.target, params.actorIsOperator);
  try {
    const challenge = guard.challenge(request.id);
    return { id: request.id, nonce: challenge.nonce, action: challenge.action, expiresAt: challenge.expiresAt, signer: challenge.signer };
  } catch (error: unknown) {
    throw signingRefused(error, request.id);
  }
}

/** Approve a request with the human's signature over its challenge; garm records it only
 *  when the signer's key consented to exactly this action, unanswered and in time. */
export function approveSignedGrantRpc(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signed">): ResultOf<"grant-signed"> {
  const guard = guardOf(directory, settings);
  const request = operatorsRequest(guard, params.target, params.actorIsOperator);
  try {
    return { id: request.id, expiresAt: guard.approveSigned(request.id, params.nonce, params.signature) };
  } catch (error: unknown) {
    throw signingRefused(error, request.id);
  }
}

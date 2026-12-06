// A human's approval of one exact action, recorded by orchd. With `grants.require_signature` off,
// the human answers `orch grant` in a terminal. With it on, the human signs the request's challenge
// with orch-guard, and orchd records the approval only when orch-guard's verifier says the human's
// key consented to exactly this action. Either way only the operator decides (Consent.bend's
// `decide_grant`, through `grantAllowed`).
import { ensureHost } from "../../../store/agent-rows.ts";
import { actionDigest, approveGrantRequest, approveSignedGrant, denyGrantRequest, grantChallenge, grantIsApproved, issueGrantChallenge, nonceSpent, pendingGrantRequest, pendingGrantRequests, recordGrantRequest, type GrantProof } from "../../../store/grant-rows.ts";
import type { OrchDir } from "../../../types/core.ts";
import { hostIdentity } from "../../../hosts/identity.ts";
import type { ParamsOf, ResultOf } from "../../client/protocol.ts";
import type { GrantAction, GrantRequest } from "../../../types/store.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import { grantAllowed, NO_CONSENT, refusalReason } from "../../../policy/grant-gate.ts";
import { verifyWithGuard } from "../guard.ts";

export function listGrants(directory: OrchDir): ResultOf<"grants"> {
  return { requests: pendingGrantRequests(directory) };
}

function pending(directory: OrchDir, target: string): GrantRequest {
  const request = pendingGrantRequest(directory, target);
  if (request === null) throw new Error(`no pending request ${target}; 'orch grant list' shows what is waiting.`);
  return request;
}

/** The host row an approval points at: the machine where the human answered, which is orchd's
 *  own, because a client only dials its own host's orchd. */
function hereHost(directory: OrchDir) {
  const host = hostIdentity();
  ensureHost(directory, host, Date.now());
  return host.id;
}

function notTheHuman(id: string): Error {
  return new Error(`only the human decides grant ${id}: run it in your own terminal, never from an agent.`);
}

export function decideGrant(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant">): ResultOf<"grant"> {
  const request = pending(directory, params.target);
  const operator = params.actorIsOperator === true;
  if (params.decision === "deny") {
    if (!operator) throw notTheHuman(request.id);
    denyGrantRequest(directory, request.id);
    return { id: request.id, decision: "deny", expiresAt: null };
  }
  if (!grantAllowed(settings.require_signature, operator, NO_CONSENT, actionDigest(request))) {
    if (!operator) throw notTheHuman(request.id);
    throw new Error(`approving grant ${request.id} takes your signature: run 'orch-guard grant ${request.id}' in your terminal.`);
  }
  return { id: request.id, decision: "approve", expiresAt: approveGrantRequest(directory, request.id, hereHost(directory), settings.approval_ttl_ms) };
}

/** Issue the challenge orch-guard asks the human to sign for one pending request. */
export function challengeGrant(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-challenge">): ResultOf<"grant-challenge"> {
  const request = pending(directory, params.target);
  if (params.actorIsOperator !== true) throw notTheHuman(request.id);
  const challenge = issueGrantChallenge(directory, request, settings.challenge_ttl_ms);
  return { id: request.id, nonce: challenge.nonce, action: { kind: request.kind, params: request.params }, expiresAt: challenge.expiresAt };
}

/** Approve a request with the human's signature over its challenge, when orch-guard's verifier
 *  says the human's key consented to exactly this action, unspent and in time. */
export function approveSignedGrantRpc(directory: OrchDir, settings: GrantSettings, params: ParamsOf<"grant-signed">): ResultOf<"grant-signed"> {
  const request = pending(directory, params.target);
  const digest = actionDigest(request);
  const challenge = grantChallenge(directory, params.nonce);
  const issued = challenge !== null && challenge.requestId === request.id ? challenge : null;
  const verdict = verifyWithGuard(settings, {
    challenge: issued,
    nonce: params.nonce,
    digest,
    signature: params.signature,
    spent: nonceSpent(directory, params.nonce),
    now: Date.now(),
  });
  if (!grantAllowed(true, params.actorIsOperator === true, verdict, digest)) {
    if ("refused" in verdict) throw new Error(`grant ${request.id} is not approved: ${refusalReason(verdict.refused)}.`);
    throw notTheHuman(request.id);
  }
  const expiresAt = approveSignedGrant(directory, request.id, hereHost(directory), settings.approval_ttl_ms, { nonce: params.nonce, signature: params.signature });
  return { id: request.id, expiresAt };
}

/** Whether a proven approval of exactly this action exists, or record the request a human
 *  quotes back, asked by `actor`. Nothing is spent here: recording the home spends the approval
 *  once the home has opened. */
export function admitHome(directory: OrchDir, action: GrantAction, actor: string | null, proof: GrantProof): { readonly granted: true } | { readonly granted: false; readonly requestId: string } {
  if (grantIsApproved(directory, action, proof)) return { granted: true };
  return { granted: false, requestId: recordGrantRequest(directory, action, actor).id };
}

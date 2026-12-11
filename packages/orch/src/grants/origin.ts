// Grants for work another host asked this one to run. The host the work runs on keeps the request,
// gates and spends the approval, and its own rules say what is gated; the host that asked, where the
// human is, decides it. A request held for that host carries its id as a param, so its approval
// never passes an action asked for here, nor an approval here passes it.
import type { OrchDir } from "../types/core.ts";
import type { HostId } from "../types/host.ts";
import type { Guard } from "../types/grants.ts";
import type { GrantAction } from "../types/store.ts";
import type { GrantRequest } from "../protocol/shapes/grants.ts";
import { withTransaction } from "../store/connection.ts";
import { decideGrantRequest, pendingGrantRequests } from "../store/grant-rows.ts";
import { storeGrants } from "./store.ts";

/** On the host doing the work: the id of the host that decides the request. */
export const ASKED_BY_PARAM = "asked_by";
/** On the host that asked: the name of the linked host whose request the human decides. */
export const FOR_HOST_PARAM = "for_host";

/** `action` as the host doing the work records it for `origin` to decide. */
export function originAction(action: GrantAction, origin: HostId): GrantAction {
  return { kind: action.kind, params: { ...action.params, [ASKED_BY_PARAM]: origin } };
}

/** The action the human approves on the asking host for `request`, which `host` holds. */
export function forHostAction(request: GrantRequest, host: string): GrantAction {
  return { kind: request.kind, params: { ...request.params, [FOR_HOST_PARAM]: host } };
}

/** Whether a request is half of a linked pair: held for another host to decide, or the human's
 *  approval here for a linked host's request. Neither is answered as a request of this host. */
export function isLinkedRequest(request: GrantRequest): boolean {
  return ASKED_BY_PARAM in request.params || FOR_HOST_PARAM in request.params;
}

/** The requests waiting for `origin` to decide, as that host asked them: without the marking param. */
export function originRequests(orchDir: OrchDir, origin: HostId): GrantRequest[] {
  return pendingGrantRequests(orchDir).flatMap((request) => request.params[ASKED_BY_PARAM] === origin
    ? [{ ...request, params: Object.fromEntries(Object.entries(request.params).filter(([name]) => name !== ASKED_BY_PARAM)) }]
    : []);
}

const DECIDED_THERE = "this request is decided on the host that asked for its agent: the human answers it there, with orch grant";

/** The grants of an agent `origin` asked this host to run: asked, gated and spent here, decided by `origin` alone. */
export function originGrants(orchDir: OrchDir, origin: HostId, now: () => number): Guard {
  const store = storeGrants(orchDir, now);
  const refuse = (): never => {
    throw new Error(DECIDED_THERE);
  };
  return {
    signing: () => null,
    signer: () => null,
    pending: () => originRequests(orchDir, origin),
    request: (action, by, reuse) => store.request(originAction(action, origin), by, reuse),
    gate: (action, by) => store.gate(originAction(action, origin), by),
    spend: (action, by) => store.spend(originAction(action, origin), by),
    approve: refuse,
    deny: refuse,
    challenge: refuse,
    approveSigned: refuse,
    setSigning: refuse,
  };
}

/** The human's decision on the asking host: approve for `ttlMs`, or deny. */
export type OriginDecision = { readonly decision: "approve"; readonly ttlMs: number } | { readonly decision: "deny" };

/** Record `origin`'s decision on request `id`, refused unless `id` waits for `origin`. Returns when
 *  the approval expires, or null for a denial. */
export function decideOriginRequest(orchDir: OrchDir, id: string, origin: HostId, decided: OriginDecision, now: number): number | null {
  return withTransaction(orchDir, () => {
    if (!originRequests(orchDir, origin).some((request) => request.id === id)) throw new Error(`no grant request ${id} waits for the host asking`);
    const expiresAt = decided.decision === "approve" ? now + decided.ttlMs : null;
    decideGrantRequest(orchDir, id, decided.decision, now, expiresAt);
    return expiresAt;
  });
}

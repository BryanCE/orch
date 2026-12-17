// Grants for work this host asked a linked host to run. The request stays on the host the work runs
// on; the human decides it here, where they are, with orch grant as for a request of this host. An
// approval is this host's own first: the layer the human chose here approves the same action naming
// the linked host (orch's own answer, or garm's signature), this orchd spends it at once, and tells
// that host, which records it for the same time to live.
import type { OrchDir } from "../../../types/core.ts";
import type { GrantSettings } from "../../../types/settings.ts";
import type { GrantRequest } from "../../../protocol/shapes/grants.ts";
import type { Guard } from "../../../types/grants.ts";
import type { RpcRequestContext } from "../../../types/daemon.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";
import { guardOf } from "../../../grants/registry.ts";
import { decideOriginRequest, forHostAction, originRequests } from "../../../grants/origin.ts";
import { requirePeer } from "./peer.ts";
import { askLinkedHosts } from "./lifecycle.ts";
import { approveFor, approveSignedFor, approveSignedGrantRpc, challengeFor, challengeGrant, decideGrant, listGrants, notTheHuman } from "./grant.ts";

/** A request a linked host holds for this host's work, and that host's name. */
interface LinkedRequest {
  readonly host: string;
  readonly request: GrantRequest;
}

/** Every request the linked hosts running this host's agents hold for it, and the hosts that did not answer. */
async function linkedRequests(state: DaemonState): Promise<{ readonly linked: LinkedRequest[]; readonly unreachable: ResultOf<"grants">["unreachable"] }> {
  const { answers, unreachable } = await askLinkedHosts(state, async (host) => (await state.hosts.link(host.name).call("peer-grants", {})).requests);
  return { linked: answers.flatMap(({ host, answer }) => answer.map((request) => ({ host, request }))), unreachable: [...unreachable] };
}

/** Where request `target` waits: on this host's own grants, or on a linked host for the operator to decide here. */
type Waiting = { readonly here: true } | { readonly here: false; readonly guard: Guard; readonly linked: LinkedRequest };

/** Where `target` waits. A linked host's request is the operator's alone to decide. */
async function waitingOn(state: DaemonState, settings: GrantSettings, target: string, actorIsOperator: boolean | undefined): Promise<Waiting> {
  const guard = guardOf(state.directory, settings, state.services.machine.getenv, state.services.machine.environ);
  if (guard.pending().some((request) => request.id === target)) return { here: true };
  if (actorIsOperator !== true) throw notTheHuman(target);
  const linked = (await linkedRequests(state)).linked.find(({ request }) => request.id === target);
  if (linked === undefined) throw new Error(`no pending request ${target}; 'orch grant list' shows what is waiting.`);
  return { here: false, guard, linked };
}

/** The request here the human answers for `linked`: its action, naming its host. Asked once; asking again is the same request. */
function askedHere(guard: Guard, linked: LinkedRequest): GrantRequest {
  return guard.request(forHostAction(linked.request, linked.host), null, true);
}

/** Approve here the request that answers `linked` with `approve`, spend that approval at once, and
 *  have the linked host record it for the same time to live. Answers when it expires. */
async function approveLinked(state: DaemonState, guard: Guard, linked: LinkedRequest, approve: (id: string) => number): Promise<number> {
  const expiresAt = approve(askedHere(guard, linked).id);
  if (!guard.spend(forHostAction(linked.request, linked.host), null)) throw new Error(`grant ${linked.request.id} was approved here but the approval did not pass: report this, it is a bug in orch.`);
  const ttlMs = expiresAt - state.services.machine.now();
  if (ttlMs <= 0) throw new Error(`grant ${linked.request.id} expired before it reached ${linked.host}: approve it again.`);
  await state.hosts.link(linked.host).call("peer-grant", { id: linked.request.id, decided: { decision: "approve", ttlMs } });
  return expiresAt;
}

/** `grants`: the requests of this host, then those the linked hosts hold for it, newest first. */
export async function listGrantsEverywhere(state: DaemonState, settings: GrantSettings): Promise<ResultOf<"grants">> {
  const here = listGrants(state.directory, settings, state.services.machine.getenv, state.services.machine.environ).map((request) => ({ ...request, host: null }));
  const { linked, unreachable } = await linkedRequests(state);
  const there = linked.map(({ host, request }) => ({ ...request, host }));
  return { requests: [...here, ...there].sort((left, right) => right.requestedAt - left.requestedAt), unreachable };
}

/** Run `here` when `params.target` waits on this host's own grants, else `there` on the linked host's request. */
async function onHostOfRequest<P extends { readonly target: string; readonly actorIsOperator?: boolean }, R>(state: DaemonState, settings: GrantSettings, params: P, here: (directory: OrchDir, settings: GrantSettings, params: P) => R, there: (guard: Guard, linked: LinkedRequest) => Promise<R>): Promise<R> {
  const waiting = await waitingOn(state, settings, params.target, params.actorIsOperator);
  return waiting.here ? here(state.directory, settings, params) : await there(waiting.guard, waiting.linked);
}

/** `grant`: decide a request of this host, or one a linked host holds for it. */
export function decideGrantAnywhere(state: DaemonState, settings: GrantSettings, params: ParamsOf<"grant">): Promise<ResultOf<"grant">> {
  return onHostOfRequest(state, settings, params, (directory, current, request) => decideGrant(directory, current, request, state.services.machine.getenv, state.services.machine.environ), async (guard, linked) => {
    if (params.decision === "deny") {
      await state.hosts.link(linked.host).call("peer-grant", { id: linked.request.id, decided: { decision: "deny" } });
      return { id: params.target, decision: "deny", expiresAt: null };
    }
    return { id: params.target, decision: "approve", expiresAt: await approveLinked(state, guard, linked, (id) => approveFor(guard, id, params.target)) };
  });
}

/** `grant-challenge`: the challenge for a request of this host, or for the one here that answers a linked host's. */
export function challengeGrantAnywhere(state: DaemonState, settings: GrantSettings, params: ParamsOf<"grant-challenge">): Promise<ResultOf<"grant-challenge">> {
  return onHostOfRequest(state, settings, params, (directory, current, request) => challengeGrant(directory, current, request, state.services.machine.getenv, state.services.machine.environ), (guard, linked) => Promise.resolve(challengeFor(guard, askedHere(guard, linked).id, params.target)));
}

/** `grant-signed`: approve with the signer's signature, here or for a linked host's request. */
export function approveSignedAnywhere(state: DaemonState, settings: GrantSettings, params: ParamsOf<"grant-signed">): Promise<ResultOf<"grant-signed">> {
  return onHostOfRequest(state, settings, params, (directory, current, request) => approveSignedGrantRpc(directory, current, request, state.services.machine.getenv, state.services.machine.environ), async (guard, linked) =>
    ({ id: params.target, expiresAt: await approveLinked(state, guard, linked, (id) => approveSignedFor(guard, id, params.target, params.nonce, params.signature)) }));
}

/** `peer-grants`: the requests this host holds for the asking host's human. */
export function peerGrants(orchDir: OrchDir, context: RpcRequestContext): ResultOf<"peer-grants"> {
  return { requests: originRequests(orchDir, requirePeer(context)) };
}

/** `peer-grant`: the asking host's human decided one of them. Only that host decides it. */
export function peerGrant(orchDir: OrchDir, params: ParamsOf<"peer-grant">, context: RpcRequestContext, now: () => number): ResultOf<"peer-grant"> {
  return { id: params.id, expiresAt: decideOriginRequest(orchDir, params.id, requirePeer(context), params.decided, now()) };
}

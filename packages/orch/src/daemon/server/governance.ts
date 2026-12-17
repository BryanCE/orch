// orchd resolves who a governed write comes from. The CLI sends its credential;
// the actor fields are stamped here, so a client can never claim an actor it is not.
import { selfIdentityOf, spaceOfAgent } from "../../identity/self.ts";
import { callerKindOf } from "../../policy/caller.ts";
import type { GovernedMethod } from "../../protocol/methods.ts";
import type { Governance } from "../../protocol/shapes/caller.ts";
import type { RpcHandler } from "../../types/daemon.ts";
import type { DaemonState } from "./state.ts";
import type { HostId } from "../../types/host.ts";

function operatorOnly(flag: string): Error {
  return new Error(`${flag} is operator-only: a driving session may only touch agents it holds.`);
}

/** The params with every actor field removed: only orchd writes them. */
function withoutActor<P extends Governance>(params: P): P {
  const bare: P = { ...params };
  delete bare.actor;
  delete bare.actorSpace;
  delete bare.actorIsOperator;
  return bare;
}


/** The governance a credential resolves to. A governed write with no credential is refused:
 *  orchd never acts on actor fields a client wrote itself. */
export function stampGovernance<P extends Governance>(state: DaemonState, params: P): P {
  const credential = params.caller;
  if (credential === undefined) throw new Error("a governed write must carry the caller's credential: orchd stamps who it comes from, and a client never says it.");
  const directory = state.directory;
  const kind = callerKindOf(state.services.here, directory, credential);
  if (params.steal === true && kind !== "operator") throw operatorOnly("--steal");
  if (params.crossSpace === true && kind !== "operator") throw operatorOnly("--space");
  const stamped = withoutActor(params);
  const actor = selfIdentityOf(state.services.here, directory, credential)?.id ?? null;
  if (actor === null) return stamped;
  stamped.actor = actor;
  const space = spaceOfAgent(directory, actor);
  if (space !== null) stamped.actorSpace = space;
  stamped.actorIsOperator = kind === "operator";
  return stamped;
}

/** The params a governed handler runs on. A local write is stamped from its credential. A write a
 *  linked host's orchd asks for was stamped and ruled on there, where its caller is, and carries no
 *  credential: a caller there is no process here. It names no actor here. */
export function governedParams<P extends Governance>(state: DaemonState, params: P, peer: HostId | undefined): P {
  return peer === undefined ? stampGovernance(state, params) : withoutActor(params);
}

/** One handler whose params are stamped before it runs. A write with no credential is refused,
 *  a linked host's included: only {@link governedOrPeer} takes one from a peer. */
export function governed<M extends GovernedMethod>(state: DaemonState, handler: RpcHandler<M>): RpcHandler<M> {
  return (params, emit, context) => handler(stampGovernance(state, params), emit, context);
}

/** {@link governed} for a write a linked host's orchd may ask for: its own orchd governed it. */
export function governedOrPeer<M extends GovernedMethod>(state: DaemonState, handler: RpcHandler<M>): RpcHandler<M> {
  return (params, emit, context) => handler(governedParams(state, params, context.peer), emit, context);
}

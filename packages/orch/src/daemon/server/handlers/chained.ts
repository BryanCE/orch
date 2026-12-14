import type { RpcRequestContext } from "../../../types/daemon.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";

/** A write forwarded from a linked host names no further host. */
export function refuseChained(context: RpcRequestContext, host: string): void {
  if (context.peer !== undefined) throw new Error(`a linked host's orchd cannot ask this one to reach ${host}`);
}

/** method's answer from host's orchd. A write forwarded from a linked host names no further host. */
export function forwardTo<M extends RpcMethod>(state: DaemonState, context: RpcRequestContext, host: string, method: M, params: ParamsOf<M>): Promise<ResultOf<M>> {
  refuseChained(context, host);
  return state.hosts.link(host).call(method, params);
}

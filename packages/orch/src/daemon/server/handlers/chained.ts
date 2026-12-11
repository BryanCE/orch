import type { RpcRequestContext } from "../../../types/daemon.ts";

/** A write forwarded from a linked host names no further host. */
export function refuseChained(context: RpcRequestContext, host: string): void {
  if (context.peer !== undefined) throw new Error(`a linked host's orchd cannot ask this one to reach ${host}`);
}

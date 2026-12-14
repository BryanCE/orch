import { PassThrough } from "node:stream";
import { hostIdFrom } from "../../src/host.ts";
import { screenConnection } from "../../src/daemon/server/screens.ts";
import type { RpcRequestContext } from "../../src/types/daemon.ts";
import { collectingHooks } from "./request-hooks.ts";

/** A call from a client on this machine, attached to no screen. Work it queues is collected and never run. */
export function localContext(): RpcRequestContext {
  return { transport: "unix", screens: screenConnection(new PassThrough()), ...collectingHooks().hooks };
}

/** A call from the orchd of linked host `id`. */
export function peerContext(id = "host0001"): RpcRequestContext {
  return { ...localContext(), peer: hostIdFrom(id) };
}

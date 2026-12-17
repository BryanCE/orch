import { rpcCall } from "../../daemon/client/rpc.ts";
import { callerCredential } from "../../identity/credential.ts";
import { hostCallTimeoutMs } from "../host.ts";
import type { DaemonClient } from "../../types/services.ts";
import type { StartupSignal } from "../../protocol/shapes/spawn.ts";

/** Whether one agent came up within the attach limit. orchd holds the request until the agent
 *  comes up or the limit passes. A request that fails, or an orchd that cannot be reached, counts
 *  as not up. */
export async function agentCameUp(services: DaemonClient, key: string, startup: StartupSignal): Promise<boolean> {
  const timeoutMs = services.settings.current().timeouts.spawn_attach_ms;
  try {
    const waited = await rpcCall(services.orchDir, "agent-wait", { caller: callerCredential(services.machine.getenv), target: key, until: { kind: "up", startup }, timeoutMs }, timeoutMs + hostCallTimeoutMs(services), services.machine.getenv);
    return waited.reached;
  } catch {
    return false;
  }
}

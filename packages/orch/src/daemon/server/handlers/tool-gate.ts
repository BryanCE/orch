// What orch rules on one tool call, asked by the agent's harness before the call runs.
import { resolveAdapter } from "../../../adapters/registry.ts";
import { gatedPatterns, lockedCommandLine } from "../../../policy/command-gate.ts";
import { readOnlyGate, readOnlyRefusal } from "../../../policy/read-only.ts";
import { agentView } from "../../../store/agent-view.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { ParamsOf, ResultOf } from "../../client/protocol.ts";

type GateRequest = ParamsOf<"tool-gate">;

/** Why a read-only agent may not make this call, or undefined when it may. A harness that names
 *  no read-only tools launches no read-only agent. */
function readOnlyReason(directory: OrchDir, request: GateRequest): string | undefined {
  const harness = agentView(directory, request.key)?.harnessId;
  const tools = typeof harness === "string" ? resolveAdapter(harness).readOnly?.tools : undefined;
  const gate = tools === undefined ? null : readOnlyGate(request.env, request.cwd, tools);
  return gate === null ? undefined : readOnlyRefusal(gate, request.tool, request.input);
}

/** Refuse the call, send its command through `orch lock`, or let it run as it is. `settings` are the agent's project's. */
export function gateToolCall(directory: OrchDir, settings: OrchSettings, request: GateRequest): ResultOf<"tool-gate"> {
  if (agentView(directory, request.key) === null) return { ruling: "refuse", reason: `agent ${request.key} does not exist` };
  const reason = readOnlyReason(directory, request);
  if (reason !== undefined) return { ruling: "refuse", reason };
  const locked = request.command === null ? undefined : lockedCommandLine(request.command, gatedPatterns(settings));
  return locked === undefined ? { ruling: "run" } : { ruling: "lock", command: locked, lockWaitMs: settings.timeouts.lock_wait_ms };
}

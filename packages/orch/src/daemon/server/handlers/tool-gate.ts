// What orch rules on one tool call of an agent, asked by the agent's harness before the call runs.
// Each restriction list is its own check: a denied command is refused, a gated command runs only on
// the human's grant, and a locked command runs under `orch lock`, which only keeps two holders apart.
import { resolveAdapter } from "../../../adapters/registry.ts";
import { gatedPatterns, lockedCommandLine, matchedPatterns, wholeCommandMatch } from "../../../policy/command-gate.ts";
import { readOnlyGate, readOnlyRefusal } from "../../../policy/read-only.ts";
import { guardFor } from "../../../grants/registry.ts";
import { agentView } from "../../../store/agent-view.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { Machine } from "../../../machine.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { GrantAction } from "../../../types/store.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import { coversAgent } from "./role-cover.ts";

type GateRequest = ParamsOf<"tool-gate">;
type Ruling = ResultOf<"tool-gate">;

/** A shell call: its command line, and the agent that makes it. */
interface ShellCall {
  readonly command: string;
  readonly request: GateRequest;
}

/** Why a read-only agent may not make this call, or undefined when it may. A harness that names
 *  no read-only tools launches no read-only agent. */
function readOnlyReason(directory: OrchDir, request: GateRequest): string | undefined {
  const harness = agentView(directory, request.key)?.harnessId;
  const tools = typeof harness === "string" ? resolveAdapter(harness).readOnly?.tools : undefined;
  const gate = tools === undefined ? null : readOnlyGate(request.env, request.cwd, tools);
  return gate === null ? undefined : readOnlyRefusal(gate, request.tool, request.input);
}

/** `denied_commands`: a whole command no agent of a covered role runs, with no grant. */
function deniedRuling(directory: OrchDir, settings: OrchSettings, call: ShellCall): Ruling | undefined {
  const denied = settings.denied_commands;
  if (!coversAgent(directory, denied.applies_to, call.request.key)) return undefined;
  const pattern = wholeCommandMatch(call.command, denied.commands);
  if (pattern === undefined) return undefined;
  return { ruling: "refuse", reason: `"${pattern}" is in denied_commands and no agent of your kind may run it. The command did not run. Run it over only the files you changed, or leave it to the human.` };
}

/** `gated_commands`: a command that runs once per grant the human approved for exactly it, here. */
function gatedRuling(directory: OrchDir, settings: OrchSettings, call: ShellCall, getenv: Machine["getenv"], environ: Machine["environ"]): Ruling | undefined {
  if (matchedPatterns(call.command, settings.gated_commands).length === 0) return undefined;
  const guard = guardFor(directory, settings.grants, call.request.key, getenv, environ);
  const action: GrantAction = { kind: "command.run", params: { command: call.command, cwd: call.request.cwd } };
  if (guard.spend(action, call.request.key)) return undefined;
  const asked = guard.request(action, call.request.key, true);
  return { ruling: "refuse", reason: `this command is in gated_commands and needs the human's approval. Ask the human to run: orch grant ${asked.id}\nThen run the exact same command again.` };
}

/** `locked_commands`: a command that runs under `orch lock`, so no two holders run it at once. */
function lockedRuling(settings: OrchSettings, call: ShellCall): Ruling | undefined {
  const command = lockedCommandLine(call.command, settings.locked_commands.commands);
  return command === undefined ? undefined : { ruling: "lock", command, lockWaitMs: settings.timeouts.lock_wait_ms };
}

/** Refuse the call, run it under `orch lock`, or let it run as it is. `settings` are the agent's project's. */
export function gateToolCall(directory: OrchDir, settings: OrchSettings, request: GateRequest, getenv: Machine["getenv"], environ: Machine["environ"]): Ruling {
  if (agentView(directory, request.key) === null) return { ruling: "refuse", reason: `agent ${request.key} does not exist` };
  const reason = readOnlyReason(directory, request);
  if (reason !== undefined) return { ruling: "refuse", reason };
  if (request.command === null || matchedPatterns(request.command, gatedPatterns(settings)).length === 0) return { ruling: "run" };
  const call: ShellCall = { command: request.command, request };
  return deniedRuling(directory, settings, call) ?? gatedRuling(directory, settings, call, getenv, environ) ?? lockedRuling(settings, call) ?? { ruling: "run" };
}

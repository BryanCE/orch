// Holding a request until something about an agent is true, where the agent runs: this orchd reads
// what its own agents report; an agent on a linked host is waited on by that host's orchd.
import { callerMayResolveFor, refuseForeignTarget } from "../../../entities/resolve.ts";
import { selectAgentStatus } from "../../../store/status-rows.ts";
import { agentView } from "../../../store/agent-view.ts";
import { presenceEntry } from "../../../presence/store.ts";
import { startupSignal } from "../../../shared/startup.ts";
import { agentWaiters, statusWaiters } from "../waiters.ts";
import { fleetStatus, type DaemonState } from "../state.ts";
import { isAgentState, type AgentState } from "../../../agent-state.ts";
import { atAgentHost, driveOnHost } from "./host.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { WaitUntil } from "../../../protocol/shapes/pane.ts";
import type { StartupSignal } from "../../../protocol/shapes/spawn.ts";

/** The state an agent this orchd runs last reported, or null when it reported none orch knows. */
function reportedState(state: DaemonState, key: string): AgentState | null {
  const reported = selectAgentStatus(state.directory, key)?.state;
  return isAgentState(reported) ? reported : null;
}

/** Whether the agent came up by its harness's start-up signal, read from its status row. */
async function upHolds(state: DaemonState, key: string, startup: StartupSignal): Promise<boolean> {
  const signal = startupSignal(startup);
  return signal !== null && (await fleetStatus(state, null)).rows.some((row) => row.key === key && signal(row));
}

/** Whether a result of the agent is stored: the run `acceptResultReport` writes and then wakes this wait on. */
function resultStored(state: DaemonState, key: string): boolean {
  return (presenceEntry(state.services.here, state.directory, key)?.result ?? null) !== null;
}

/** Whether `until` holds for the agent now. */
function holdsNow(state: DaemonState, key: string, until: WaitUntil): boolean | Promise<boolean> {
  switch (until.kind) {
    case "state":
      return reportedState(state, key) === until.status;
    case "up":
      return upHolds(state, key, until.startup);
    case "result":
      return resultStored(state, key);
    case "registered":
      return agentView(state.directory, key) !== null;
    default: {
      const exhaustive: never = until;
      throw new Error(`unknown wait ${String(exhaustive)}`);
    }
  }
}

/** Wait until `until` holds for an agent this orchd runs, or until `timeoutMs` passes. A registered
 *  agent is waited on by its row, every other kind by its status. */
export async function waitHere(state: DaemonState, key: string, until: WaitUntil, timeoutMs: number): Promise<ResultOf<"agent-wait">> {
  const waiters = until.kind === "registered" ? agentWaiters : statusWaiters;
  const reached = await waiters.settledWithin([key], timeoutMs, () => holdsNow(state, key, until));
  return { reached, state: reportedState(state, key) };
}

/** `agent-wait`: wait on an agent wherever it runs. */
export async function waitAnywhere(state: DaemonState, params: ParamsOf<"agent-wait">): Promise<ResultOf<"agent-wait">> {
  const { target: key, until, timeoutMs } = params;
  // A report for a key is accepted with no caller, and its refusal already says whether the agent exists, so this wait tells a caller nothing more.
  // A registered agent may not exist yet, so no host is found for it: this orchd answers.
  if (until.kind === "registered") return await waitHere(state, key, until, timeoutMs);
  if (!callerMayResolveFor(state.services.here, state.directory, params.caller, { key })) refuseForeignTarget(key);
  return await atAgentHost(state, key, {
    here: () => waitHere(state, key, until, timeoutMs),
    there: async (link) => {
      const { reached, state: last } = await driveOnHost(state, link, { action: "wait", key, until, timeoutMs, actor: null });
      return { reached, state: last };
    },
  });
}

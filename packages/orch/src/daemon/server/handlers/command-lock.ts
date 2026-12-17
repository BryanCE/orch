// orchd's answer to `orch lock`: make a locked command wait while a live process holds its
// pattern, else take every pattern at once so two wrappers can never each hold half of what
// the other needs. A lock keeps holders apart and does nothing else.
import { MS_PER_SECOND } from "../../../units.ts";
import { matchedPatterns } from "../../../policy/command-gate.ts";
import { isAgentState } from "../../../agent-state.ts";
import { agentView } from "../../../store/agent-view.ts";
import { presenceEntry } from "../../../presence/store.ts";
import { writeAgentState } from "../status-report.ts";
import { releaseCommandLocks, selectCommandLocks, takeCommandLocks, type CommandLockRow } from "../../../store/command-lock-rows.ts";
import { transitionEventFromRow } from "../status-events.ts";
import { lockWaiters } from "../waiters.ts";
import { holderIsDead } from "../command-lock-holders.ts";
import type { AgentState } from "../../../agent-state.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { NotifyEvent } from "../../../protocol/notify.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { HostedProcess } from "../../../protocol/shapes/caller.ts";
import { coversAgent } from "./role-cover.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

/** One lock request, with the caller's process as orchd read it from the OS. */
export type LockRequest = Omit<ParamsOf<"command-lock">, "pid"> & { readonly process: HostedProcess; readonly now: () => number };
type LockParams = LockRequest;
type LockSettings = Pick<OrchSettings, "locked_commands"> & { timeouts: Pick<OrchSettings["timeouts"], "lock_wait_ms"> };
type Publish = (event: NotifyEvent) => void;

function heldBy(params: LockParams): (row: CommandLockRow) => boolean {
  const { host, pid, startToken } = params.process;
  return (row) => row.hostId === host && row.pid === pid && row.startToken === startToken;
}

function holderName(directory: OrchDir, row: CommandLockRow): string {
  if (row.agentId === null) return `pid ${row.pid}`;
  return agentView(directory, row.agentId)?.name ?? row.agentId;
}

function seconds(ms: number): string {
  return `${Math.round(ms / MS_PER_SECOND)}s`;
}

function stateOf(here: Here, directory: OrchDir, agent: string): AgentState | undefined {
  const state = presenceEntry(here, directory, agent)?.status?.state;
  return isAgentState(state) ? state : undefined;
}

/** Record the agent's lock state and publish the move, with why in `reason`. */
function moveAgent(here: Here, directory: OrchDir, agent: string, from: AgentState, to: "waiting" | "working", reason: string, publish: Publish, now: () => number): void {
  const at = now();
  const { current } = writeAgentState(here, directory, agent, { state: to }, at);
  publish({ ...transitionEventFromRow(directory, current, from, to, new Date(at)), reason });
}

/** A live holder blocks: wait, or give up once `timeouts.lock_wait_ms` has passed. */
function blockedVerdict(here: Here, directory: OrchDir, limitMs: number, waitedMs: number, blocking: CommandLockRow, agent: string | null, publish: Publish, now: () => number): ResultOf<"command-lock"> {
  const holder = holderName(directory, blocking);
  if (waitedMs >= limitMs) {
    if (agent !== null) moveAgent(here, directory, agent, "waiting", "working", `gave up on "${blocking.pattern}" after ${seconds(waitedMs)}, held by ${holder}`, publish, now);
    return { verdict: "gave-up", pattern: blocking.pattern, holder, waitedMs };
  }
  const state = agent === null ? undefined : stateOf(here, directory, agent);
  if (agent !== null && state !== undefined && state !== "waiting") moveAgent(here, directory, agent, state, "waiting", `waiting for "${blocking.pattern}", held by ${holder}`, publish, now);
  return { verdict: "wait", pattern: blocking.pattern, holder, since: blocking.acquiredAt };
}

/** The locked patterns this command must hold and does not yet. An agent outside
 *  `locked_commands.applies_to` holds none; the human's own `orch lock` always waits. */
function wantedPatterns(directory: OrchDir, locked: LockSettings["locked_commands"], params: LockParams, agent: string | null): string[] {
  if (agent !== null && !coversAgent(directory, locked.applies_to, agent)) return [];
  return matchedPatterns(params.command, locked.commands).filter((pattern) => !params.held.includes(pattern));
}

/** The ruling on the lock as it stands now: run and take it, or wait or give up. */
function ruleLock(here: Here, directory: OrchDir, settings: LockSettings, params: LockParams, publish: Publish): ResultOf<"command-lock"> {
  const agent = params.agent !== null && agentView(directory, params.agent) !== null ? params.agent : null;
  const wanted = wantedPatterns(directory, settings.locked_commands, params, agent);
  const rows = selectCommandLocks(directory, wanted);
  const own = heldBy(params);
  const blocking = rows.find((row) => !own(row) && !holderIsDead(here, directory, row));
  const waitedMs = params.now() - params.waitingSince;
  if (blocking) return blockedVerdict(here, directory, settings.timeouts.lock_wait_ms, waitedMs, blocking, agent, publish, params.now);

  const acquiredAt = params.now();
  const fresh = wanted.filter((pattern) => !rows.some((row) => row.pattern === pattern && own(row)));
  const taken = fresh.map((pattern) => ({ pattern, hostId: params.process.host, pid: params.process.pid, startToken: params.process.startToken, agentId: agent, command: params.command, acquiredAt }));
  takeCommandLocks(directory, taken, rows.filter((row) => !own(row)).map((row) => row.pattern));
  if (agent !== null && stateOf(here, directory, agent) === "waiting") moveAgent(here, directory, agent, "waiting", "working", `got "${wanted.join('", "')}" after ${seconds(waitedMs)}`, publish, params.now);
  return { verdict: "run", patterns: wanted };
}

/** The reply to a request. A held request with a live holder waits on that pattern until the
 *  lock frees or the wait limit passes, so its reply is `run` or `gave-up`. A change of that
 *  pattern wakes it and it rules again. */
export async function lockCommand(here: Here, directory: OrchDir, settings: LockSettings, params: LockParams, publish: Publish): Promise<ResultOf<"command-lock">> {
  let ruling = ruleLock(here, directory, settings, params, publish);
  while (params.hold && ruling.verdict === "wait") {
    const pattern = ruling.pattern;
    const held = await lockWaiters.settledWithin([pattern], settings.timeouts.lock_wait_ms - (params.now() - params.waitingSince), () => {
      ruling = ruleLock(here, directory, settings, params, publish);
      return ruling.verdict !== "wait" || ruling.pattern !== pattern;
    });
    if (!held) ruling = ruleLock(here, directory, settings, params, publish);
  }
  return ruling;
}

export function unlockCommand(directory: OrchDir, process: HostedProcess): ResultOf<"command-unlock"> {
  for (const pattern of releaseCommandLocks(directory, process)) lockWaiters.changed(pattern);
  return { ok: true };
}

/** Events composed from the agent_status row. The daemon accepted the report at the socket boundary; nothing here re-validates. */
import type { AgentState } from "../../shared/harness.ts";
import { abstractAgentLabel } from "../../notify/format.ts";
import { modelSpec } from "../../policy/thinking.ts";
import { pendingQuestion } from "../../store/question-rows.ts";
import { agentView } from "../../store/agent-view.ts";
import { filesTouchedOf } from "../../store/status-rows.ts";
import type { AgentStatusRow } from "../../protocol/shapes/fleet.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import type { OrchDir } from "../../types/core.ts";
import type { HostIdentity } from "../../protocol/shapes/host.ts";
import { collapse } from "../../util.ts";
import { truncate } from "../../text.ts";
import { stripWorkerHeader } from "../../worker-prompt.ts";

/** The host an event about an agent names: the host the agent runs on. Null when the store
 *  holds no agent with this id: a key that names no agent has no host, and each caller says
 *  what its event is about then. */
export function eventHost(orchDir: OrchDir, key: string): HostIdentity | null {
  return agentView(orchDir, key)?.environment.host ?? null;
}

/** {@link eventHost} for an agent the caller read from a row that references it. */
export function heldAgentHost(orchDir: OrchDir, key: string): HostIdentity {
  const host = eventHost(orchDir, key);
  if (host === null) throw new Error(`${key} names no agent the store holds`);
  return host;
}

type TransitionEvent = Extract<NotifyEvent, { readonly type: "transition" }>;
type AskingEvent = Extract<NotifyEvent, { readonly type: "asking" }>;

function tokensOf(row: AgentStatusRow): TransitionEvent["tokens"] {
  const values = [row.tokensIn, row.tokensOut, row.cacheRead, row.cacheWrite];
  if (values.every((value) => value === null)) return undefined;
  return {
    ...(row.tokensIn === null ? {} : { input: row.tokensIn }),
    ...(row.tokensOut === null ? {} : { output: row.tokensOut }),
    ...(row.cacheRead === null ? {} : { cacheRead: row.cacheRead }),
    ...(row.cacheWrite === null ? {} : { cacheWrite: row.cacheWrite }),
  };
}

function composeBase(
  orchDir: OrchDir,
  row: AgentStatusRow,
  state: AgentState,
  now: Date,
): Omit<TransitionEvent, "type" | "oldState" | "newState"> {
  const key = row.agentId;
  const view = agentView(orchDir, key);
  const holder = view?.heldBy?.orchId;
  const space = view?.environment.space ?? undefined;
  const asked = state === "asking" ? pendingQuestion(orchDir, key)?.question : undefined;
  const question = asked ?? row.blockedMessage ?? undefined;
  const strippedTask = row.task === null ? undefined : stripWorkerHeader(row.task);
  const task = state === "asking" && question
    ? `Q: ${truncate(collapse(question), 80)}`
    : strippedTask
      ? truncate(collapse(strippedTask), 80)
      : undefined;
  const lastError = row.lastError ? collapse(row.lastError) : undefined;
  const lastText = row.lastText ? collapse(row.lastText) : undefined;
  const reason = state === "error" || state === "aborted"
    ? lastError
    : state === "blocked" || state === "asking"
      ? (question ? collapse(question) : undefined)
      : undefined;
  const filesTouched = filesTouchedOf(row);

  return {
    key,
    // A status row references its agent, so the store holds it.
    host: view?.environment.host ?? heldAgentHost(orchDir, key),
    space,
    agent: view?.name ?? abstractAgentLabel(space ?? "space", key),
    name: view?.name ?? null,
    dispatchId: row.dispatchId ?? undefined,
    spawnedBy: view?.spawnedBy ?? undefined,
    ...(holder === undefined ? {} : { holder }),
    spawnedByLabel: view?.spawnedByName ?? undefined,
    tab: null,
    model: row.modelId ? modelSpec(row.modelId, row.thinking ?? undefined) : null,
    ts: now.toISOString(),
    task,
    cost: row.cost ?? undefined,
    lastError,
    lastText,
    reason,
    ctxPercent: row.contextPercent ?? undefined,
    tokens: tokensOf(row),
    filesTouched: filesTouched.length > 0 ? filesTouched : undefined,
  };
}

export function transitionEventFromRow(
  orchDir: OrchDir,
  row: AgentStatusRow,
  previous: AgentState,
  state: Exclude<AgentState, "asking">,
  now = new Date(),
): TransitionEvent {
  return {
    ...composeBase(orchDir, row, state, now),
    type: "transition",
    oldState: previous,
    newState: state,
  };
}

export function askingEventFromRow(
  orchDir: OrchDir,
  row: AgentStatusRow,
  previous: AgentState,
  askCount: number,
  gaveUp: boolean,
  now = new Date(),
): AskingEvent {
  return {
    ...composeBase(orchDir, row, "asking", now),
    type: "asking",
    oldState: previous,
    newState: "asking",
    askCount,
    gaveUp,
  };
}

type HarnessEvent = Extract<NotifyEvent, { readonly type: "harness" }>;

/** What a harness's extension says about one event of its session: the harness's own name for
 *  it, when it happened, and a summary. */
export interface ReportedHarnessEvent { readonly event: string; readonly at: number; readonly summary: string }

/** The event orchd publishes for one event a harness's extension reported, its summary cut at `summaryChars`. */
export function harnessEventFromReport(orchDir: OrchDir, key: string, reported: ReportedHarnessEvent, summaryChars: number): HarnessEvent {
  const view = agentView(orchDir, key);
  if (view === null) throw new Error(`agent ${key} does not exist`);
  const holder = view.heldBy?.orchId;
  return {
    type: "harness",
    key,
    host: view.environment.host,
    space: view.environment.space ?? undefined,
    agent: view.name,
    name: view.name,
    spawnedBy: view.spawnedBy ?? undefined,
    ...(holder === undefined ? {} : { holder }),
    spawnedByLabel: view.spawnedByName ?? undefined,
    tab: null,
    model: null,
    newState: "harness",
    event: reported.event,
    summary: truncate(collapse(reported.summary), summaryChars),
    ts: new Date(reported.at).toISOString(),
  };
}

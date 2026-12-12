import type { OrchDir } from "./types/core.ts";
import { randomUUID } from "node:crypto";
import { agentById } from "./store/agent-rows.ts";
import { currentSpace, currentTuning } from "./store/interval-rows.ts";
import { matchesModelPattern } from "./settings/read.ts";
import { currentLease, holdsLease, leasesByOrch } from "./store/lease-rows.ts";
import { errorMessage } from "./util.ts";
import { laneOf } from "./store/lane-rows.ts";
import { withTransaction } from "./store/connection.ts";
import {
  agentsInTaskScope,
  allTasks,
  attemptsOf,
  insertCancellation,
  insertAttempt,
  enqueueTask,
  openIntake,
  closeIntake,
  intakesOf,
  openTasksInScope,
  settleAttempt,
  taskById,
  taskState,
  updateTask,
  deleteUnrunnableTask,
  rescopeTask,
  type AttemptRow,
  type TaskRow,
} from "./store/task-rows.ts";

import type { AgentRow } from "./types/store.ts";
import { type TaskScopeSelection, type TaskState } from "./types/queue.ts";
import type { PackIntakeRec, TaskAttemptRec, TaskOptions, TaskRec } from "./protocol/shapes/queue.ts";
import { TASK_OPTIONS } from "./protocol/shapes/queue.ts";
import { JSON_VALUE, isJsonValue } from "./protocol/shapes/json.ts";
export type { PackIntakeRec, TaskOptions, TaskRec, TaskScopeSelection };
export const STALE_TASK_AGE_MS = 24 * 60 * 60 * 1000;

function mapAttempt(row: AttemptRow): TaskAttemptRec {
  return {
    since: row.since,
    until: row.until,
    agentId: row.agentId,
    dispatchId: row.dispatchId,
    outcome: row.outcome,
    result: isJsonValue(row.result) ? row.result : null,
    error: row.error,
  };
}

function mapTask(orchDir: OrchDir, row: TaskRow, knownState?: TaskState): TaskRec {
  const opts = TASK_OPTIONS.safeParse(row.opts);
  if (!opts.success) throw new Error(`Malformed task options for task ${row.id}`);
  const attempts = attemptsOf(orchDir, row.id).map(mapAttempt);
  const newest = attempts.at(-1);
  const updatedAt = newest?.until ?? newest?.since ?? row.createdAt;
  const state = knownState ?? taskState(orchDir, row.id) ?? "queued";
  return {
    id: row.id,
    text: row.text,
    opts: opts.data,
    enqueuedBy: row.enqueuedBy,
    scopeAgentId: row.scopeAgentId,
    scopePackId: row.scopePackId,
    scopeSpaceId: row.scopeSpaceId,
    createdAt: new Date(row.createdAt).toISOString(),
    updatedAt: new Date(updatedAt).toISOString(),
    state,
    stale: state === "queued"
      && Date.now() - row.createdAt >= STALE_TASK_AGE_MS,
    attempts,
  };
}

export function requireTask(orchDir: OrchDir, id: string): TaskRec {
  const row = taskById(orchDir, id);
  if (!row) throw new Error(`Unknown queue task: ${id}`);
  return mapTask(orchDir, row);
}

/** Packs an agent may put work into: the one it is a member of, plus every pack
 *  it currently holds a live agent in. Adoption earns the right; provenance on
 *  its own never earns it (Cq1). */
function packsOpenTo(orchDir: OrchDir, enqueuer: AgentRow): Set<string> {
  const packs = new Set([enqueuer.rootAgentId]);
  for (const lease of leasesByOrch(orchDir, enqueuer.id)) {
    const held = agentById(orchDir, lease.agentId);
    if (held && held.ending == null) packs.add(held.rootAgentId);
  }
  return packs;
}

/** The space an agent is in right now, or null when it is in none. */
function spaceOf(orchDir: OrchDir, agentId: string): string | null {
  return currentSpace(orchDir, agentId)?.spaceId ?? null;
}

function selectedScope(orchDir: OrchDir, enqueuedBy: string, selection: TaskScopeSelection) {
  const enqueuer = agentById(orchDir, enqueuedBy);
  if (!enqueuer) throw new Error(`Unknown task enqueuer: ${enqueuedBy}`);
  const chosen = [selection.agentId, selection.packId, selection.spaceId].filter((value) => value !== undefined);
  if (chosen.length > 1) throw new Error("A task must select exactly one scope");
  if (selection.agentId !== undefined) {
    const lease = currentLease(orchDir, selection.agentId);
    if (selection.agentId !== enqueuedBy && lease?.orchId !== enqueuedBy) {
      throw new Error(`Agent-scoped enqueue requires the lease for ${selection.agentId}`);
    }
    return { scopeAgentId: selection.agentId } as const;
  }
  if (selection.packId !== undefined) {
    if (!packsOpenTo(orchDir, enqueuer).has(selection.packId)) {
      throw new Error(`Pack-scoped enqueue requires holding a live agent in pack ${selection.packId}`);
    }
    return { scopePackId: selection.packId } as const;
  }
  if (selection.spaceId !== undefined) {
    if (spaceOf(orchDir, enqueuedBy) !== selection.spaceId) {
      throw new Error(`Space-scoped enqueue requires the enqueuer to be in space ${selection.spaceId}`);
    }
    return { scopeSpaceId: selection.spaceId } as const;
  }
  return { scopePackId: enqueuer.rootAgentId } as const;
}

/** Only the pack's own holder may speak for it. Same right as pack-scoped
 *  enqueue: membership, or a live lease on one of its members. */
function requirePackRight(orchDir: OrchDir, packId: string, byAgentId: string): void {
  const actor = agentById(orchDir, byAgentId);
  if (!actor || actor.ending != null) throw new Error(`Unknown live agent: ${byAgentId}`);
  if (!packsOpenTo(orchDir, actor).has(packId)) {
    throw new Error(`Recording intake for pack ${packId} requires holding a live agent in it`);
  }
}

/** Every intake a pack has ever recorded, open and closed, oldest first. */
export function packIntakes(orchDir: OrchDir, packId: string): PackIntakeRec[] {
  return intakesOf(orchDir, packId);
}

/** The consuming half of space scope (Cq3). Publishing into a space is only an
 *  offer; a pack takes work from that pool only once its holder opts it in. */
export function openPackIntake(
  orchDir: OrchDir,
  packId: string,
  spaceId: string,
  byAgentId: string,
  since = Date.now(),
): PackIntakeRec[] {
  requirePackRight(orchDir, packId, byAgentId);
  openIntake(orchDir, packId, spaceId, since);
  return packIntakes(orchDir, packId);
}

/** Withdraw a pack's consent. The offer stands; this pack stops consuming it. */
export function closePackIntake(
  orchDir: OrchDir,
  packId: string,
  spaceId: string,
  byAgentId: string,
  until = Date.now(),
): PackIntakeRec[] {
  requirePackRight(orchDir, packId, byAgentId);
  const open = packIntakes(orchDir, packId).find((intake) => intake.spaceId === spaceId && intake.until === null);
  if (!open) throw new Error(`Pack ${packId} has no open intake for space ${spaceId}`);
  closeIntake(orchDir, packId, spaceId, Math.max(until, open.since + 1));
  return packIntakes(orchDir, packId);
}

/** Enqueue into one typed scope. No explicit scope means the enqueuer's pack. */
export function addTask(
  orchDir: OrchDir,
  text: string,
  opts: TaskOptions = {},
  enqueuedBy: string,
  scope: TaskScopeSelection = {},
): TaskRec {
  const [task] = addTasks(orchDir, [text], opts, enqueuedBy, scope);
  return task;
}

/** Enqueue every text, in order, under one scope and one set of options. All land or none do. */
export function addTasks(
  orchDir: OrchDir,
  texts: readonly [string, ...string[]],
  opts: TaskOptions,
  enqueuedBy: string,
  scope: TaskScopeSelection = {},
): [TaskRec, ...TaskRec[]] {
  const selected = selectedScope(orchDir, enqueuedBy, scope);
  const createdAt = Date.now();
  // FIFO is by created_at: each task gets its own instant, so the queue takes them in the order given.
  const insert = (text: string, index: number): string => {
    const id = randomUUID();
    enqueueTask(orchDir, { id, text, opts, enqueuedBy, createdAt: createdAt + index, ...selected });
    return id;
  };
  const [first, ...rest] = texts;
  const ids = withTransaction(orchDir, () => ({ first: insert(first, 0), rest: rest.map((text, index) => insert(text, index + 1)) }));
  return [requireTask(orchDir, ids.first), ...ids.rest.map((id) => requireTask(orchDir, id))];
}

export function listTasks(orchDir: OrchDir): TaskRec[] {
  return allTasks(orchDir).map((row) => mapTask(orchDir, row, row.state));
}

export function history(orchDir: OrchDir): TaskRec[] {
  return listTasks(orchDir).filter((task) => task.state === "done" || task.state === "failed" || task.state === "cancelled");
}

export function cancelTask(
  orchDir: OrchDir,
  id: string,
  cancelledBy: string,
  options: { human?: boolean } = {},
): TaskRec {
  const task = requireTask(orchDir, id);
  const targeted = agentsInTaskScope(orchDir, id);
  const permitted = options.human === true
    || task.enqueuedBy === cancelledBy
    || targeted.some((agentId) => holdsLease(orchDir, agentId, cancelledBy));
  if (!permitted) return { ...task, error: "Cancellation is not permitted for this caller" };
  if (task.state === "cancelled") return task;
  insertCancellation(orchDir, id, cancelledBy);
  return requireTask(orchDir, id);
}

/** Edit task text/options only as its enqueuer and only before the first claim. */
export function editTask(
  orchDir: OrchDir,
  id: string,
  editedBy: string,
  changes: { text?: string; opts?: unknown },
): TaskRec {
  const task = requireTask(orchDir, id);
  try {
    updateTask(orchDir, id, editedBy, changes);
    return requireTask(orchDir, id);
  } catch (error: unknown) {
    return { ...task, error: errorMessage(error) };
  }
}

/** Take an orphaned task onto the taker's existing pack. */
export function takeOnTask(orchDir: OrchDir, id: string, takerId: string): TaskRec {
  const taker = agentById(orchDir, takerId);
  if (!taker || taker.ending != null) throw new Error(`Unknown live task taker: ${takerId}`);
  rescopeTask(orchDir, id, taker.rootAgentId);
  return requireTask(orchDir, id);
}

/** Reap is an explicit resolution for an unrunnable task, never a timer. */
export function reapTask(orchDir: OrchDir, id: string, _byAgentId?: string): boolean {
  return deleteUnrunnableTask(orchDir, id);
}

function agentMayClaim(task: TaskRec, agentId: string): boolean {
  return task.scopeAgentId === agentId
    || task.scopePackId !== null
    || task.scopeSpaceId !== null;
}

/** Whether the agent drains the task's lane and runs the harness and model the task asks for. */
function fitsAgent(orchDir: OrchDir, task: TaskRec, agentId: string): boolean {
  const { harness, model, lane } = task.opts;
  if ((lane ?? null) !== laneOf(orchDir, agentId)) return false;
  if (harness !== undefined && agentById(orchDir, agentId)?.harnessId !== harness) return false;
  if (model === undefined) return true;
  const running = currentTuning(orchDir, agentId)?.model;
  return running !== undefined && matchesModelPattern([model], running);
}

/** A claim is the attempt INSERT. A unique-index collision is the expected lost race. */
export function claimTask(orchDir: OrchDir, id: string, agentId: string, dispatchId: string): boolean {
  const task = requireTask(orchDir, id);
  if ((task.state !== "queued" && task.state !== "failed") || !agentMayClaim(task, agentId) || !fitsAgent(orchDir, task, agentId)) return false;
  const eligible = openTasksInScope(orchDir, { agentId }).some((row) => row.id === id)
    || (task.state === "failed" && scopeIncludesAgent(orchDir, task, agentId));
  if (!eligible) return false;
  const since = Math.max(Date.now(), (task.attempts.at(-1)?.since ?? 0) + 1);
  try {
    insertAttempt(orchDir, id, agentId, dispatchId, since);
    return true;
  } catch (error) {
    if (/one_open_attempt|UNIQUE constraint failed: task_attempts\.task_id/i.test(String(error))) return false;
    throw error;
  }
}

function scopeIncludesAgent(orchDir: OrchDir, task: TaskRec, agentId: string): boolean {
  const agent = agentById(orchDir, agentId);
  if (!agent || agent.ending) return false;
  if (task.scopeAgentId !== null) return task.scopeAgentId === agentId;
  if (task.scopePackId !== null) return task.scopePackId === agent.rootAgentId;
  if (task.scopeSpaceId !== null) {
    return openTasksInScope(orchDir, { agentId }).some((row) => row.id === task.id);
  }
  return false;
}

/** FIFO selection among tasks claimable by this agent under scope and retry policy. */
export function nextQueuedTask(orchDir: OrchDir, agentId: string, maxRetries: number, knownTasks?: TaskRec[]): TaskRec | undefined {
  return (knownTasks ?? listTasks(orchDir))
    .filter((task) => (task.state === "queued" || task.state === "failed") && scopeIncludesAgent(orchDir, task, agentId) && fitsAgent(orchDir, task, agentId))
    .filter((task) => task.attempts.length < maxRetries + 1)
    .sort((a, b) => a.createdAt.localeCompare(b.createdAt) || a.id.localeCompare(b.id))[0];
}

export function taskShouldRetry(task: TaskRec, maxRetries: number): boolean {
  return task.attempts.length < maxRetries + 1;
}

function openAttempt(task: TaskRec): TaskAttemptRec {
  const attempt = task.attempts.at(-1);
  if (attempt?.until !== null) throw new Error(`Task ${task.id} has no open attempt`);
  return attempt;
}

function settleTaskAttempt(orchDir: OrchDir, id: string, outcome: "done" | "failed", values: { result?: unknown; error?: string }): TaskRec {
  const task = requireTask(orchDir, id);
  const attempt = openAttempt(task);
  settleAttempt(orchDir, id, attempt.since, Math.max(Date.now(), attempt.since + 1), outcome, values);
  return requireTask(orchDir, id);
}

export function recordTaskDone(orchDir: OrchDir, id: string, result?: unknown): TaskRec {
  return settleTaskAttempt(orchDir, id, "done", { result: result === undefined ? undefined : JSON_VALUE.parse(result) });
}

export function recordTaskFailure(orchDir: OrchDir, id: string, error: string): TaskRec {
  return settleTaskAttempt(orchDir, id, "failed", { error });
}

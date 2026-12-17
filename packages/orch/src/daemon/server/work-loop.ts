import { validProjectSettings } from "../../settings/project.ts";
import { agentProjectDirectory } from "./project-settings.ts";
import type { OrchDir } from "../../types/core.ts";
import { randomUUID } from "node:crypto";
import { mapWithLimit } from "../../util.ts";
import { writeDelivery } from "../../shared/delivery.ts";
import { displayName } from "../../shared/display-name.ts";
import {
  claimTask,
  listTasks,
  nextQueuedTask,
  requireTask,
  recordTaskDone,
  recordTaskFailure,
  type TaskRec,
} from "../../queue.ts";
import { emitAndNotify } from "./events.ts";
import { askingEventFromRow, eventHost } from "./status-events.ts";
import { deliverTaskResult } from "./result-delivery.ts";
import { loadPresence } from "../../presence/store.ts";
import { pendingQuestions, type QuestionRow } from "../../store/question-rows.ts";
import { selectAgentStatus } from "../../store/status-rows.ts";
import { workerHeaderFor, workerPlaceContext, workerRules } from "../../worker-prompt.ts";
import { agentExtension } from "../../store/extension-rows.ts";
import { storedHeaderContext } from "./agent-policy.ts";
import { abstractAgentLabel } from "../../notify/format.ts";
import { getAdapter } from "../../adapters/registry.ts";
import { isAgentId } from "../../shared/agent-id.ts";
import { agentView } from "../../store/agent-view.ts";
import { sweepExpiredRows } from "./retention.ts";
import type { PresenceEntry } from "../../protocol/shapes/fleet.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import type { TaskState } from "../../types/queue.ts";
import type { WorkOptions } from "../../types/daemon.ts";
import type { DeliveryAck } from "../../types/control.ts";
import { orchDirAt } from "../../orch-dir.ts";
import { recordedProcessIsLive } from "../../process-place.ts";
import type { Here } from "../../protocol/shapes/host.ts";
import type { Machine } from "../../machine.ts";
export type { WorkOptions };

function agentIdle(entry: PresenceEntry): boolean {
  const state = entry.status?.state;
  return entry.liveness === "alive" && (state === "idle" || state === "done");
}

/** One idle process, and the agent orch minted for it. */
interface Runner {
  entry: PresenceEntry;
  agentId: string;
}

/** The agent behind an idle process, or null when orch has no live row for it.
 *  A process with no row belongs to no pack, so no scope reaches it and no
 *  queued task may go to it. */
function runnerOf(orchDir: OrchDir, entry: PresenceEntry): Runner | null {
  const agentId = isAgentId(entry.key) ? entry.key : undefined;
  if (agentId === undefined) return null;
  if (agentView(orchDir, agentId)?.endedAt !== null) return null;
  return { entry, agentId };
}

/** Every live process orch has a row for, addressable by the id its attempts carry. */
function runnersByAgent(orchDir: OrchDir, presence: ReadonlyMap<string, PresenceEntry>): Map<string, Runner> {
  const runners = new Map<string, Runner>();
  for (const entry of presence.values()) {
    const runner = runnerOf(orchDir, entry);
    if (runner) runners.set(runner.agentId, runner);
  }
  return runners;
}

/** True when the agent's reported status speaks for THIS task's dispatch: the ids
 *  match, or the bridge reports none at all (hook-based harnesses cannot attribute
 *  one). A status carrying a DIFFERENT id is another prompt's — an orchestrator's
 *  own dispatch, say — and settling from it is how results crossed wires. */
function currentAttempt(task: TaskRec) {
  return task.attempts.at(-1);
}

export function statusSpeaksForTask(status: { dispatchId?: string | null; updatedAt?: number } | null, task: TaskRec): boolean {
  if (!status) return false;
  const attempt = currentAttempt(task);
  // A status reported before this attempt began is the agent's previous prompt's.
  if (attempt !== undefined && status.updatedAt !== undefined && status.updatedAt < attempt.since) return false;
  return status.dispatchId === null || status.dispatchId === undefined || status.dispatchId === attempt?.dispatchId;
}

function buildTaskHeader(here: Here, orchDir: OrchDir, view: ReturnType<typeof agentView>, options: WorkOptions, runnerId: string | undefined): string {
  // The daemon is not this agent's spawner; provenance names it. Only a spawner
  // still writing live presence can receive the reply the clause instructs, and
  // a presence key is that spawner's minted id.
  const spawnerKey = view?.spawnedBy;
  const spawnerRepliable = typeof spawnerKey === "string" && recordedProcessIsLive(here, orchDir, spawnerKey);
  const adapterId = view?.harnessId;
  const rules = workerRules(validProjectSettings(options.settingsFor(runnerId === undefined ? null : agentProjectDirectory(orchDir, runnerId))));
  const adapter = adapterId ? getAdapter(adapterId) : undefined;
  const extension = adapter === undefined || view === null ? undefined : agentExtension(orchDir, view.id, adapter);
  return workerHeaderFor(extension, { spawnerRepliable, ...workerPlaceContext(view ?? undefined), ...rules, ...(runnerId === undefined ? {} : storedHeaderContext(orchDir, runnerId)) });
}

function prepareTaskDispatch(here: Here, options: WorkOptions, entry: PresenceEntry, task: TaskRec, orchDir: OrchDir) {
  // The key is the identity; everything else about the agent is COMPOSED from
  // the tables that own each fact, never decoded out of the address.
  const runnerId = currentAttempt(task)?.agentId ?? (isAgentId(entry.key) ? entry.key : undefined);
  const view = runnerId === undefined ? null : agentView(orchDir, runnerId);
  const header = buildTaskHeader(here, orchDir, view, options, runnerId);
  const prompt = `${header}\n\n${task.text}`;
  // The claim's dispatch id rides every attempt: the bridge acks per id, so a
  // retry of the same id can never deliver the prompt twice, and the agent's
  // status/result echo the id the settle path verifies against.
  const dispatchId = currentAttempt(task)?.dispatchId ?? randomUUID();
  const correlated = options.logger.forCorrelation(dispatchId);
  const log = runnerId === undefined ? correlated : correlated.forAgent(runnerId);
  return { prompt, dispatchId, log };
}

/** Where the task's prompt went: the agent's outbox or its input. Its status reports say the rest. */
function reportTaskDelivery(options: WorkOptions, entry: PresenceEntry, task: TaskRec, orchDir: OrchDir, ack: DeliveryAck): void {
  writeDelivery({
    target: entry.key,
    name: displayName(agentView(orchDir, entry.key)?.name, entry.key),
    action: "task",
    id: task.id,
    ack,
  }, { json: options.json === true, suffix: "" });
}

/** Send a task's prompt to its agent once, through its outbox. A delivery that fails throws to the caller, which settles the task. */
async function dispatchTask(here: Here, options: WorkOptions, entry: PresenceEntry, task: TaskRec): Promise<void> {
  const orchDir = orchDirAt(options.orchDir);
  const { prompt, dispatchId, log } = prepareTaskDispatch(here, options, entry, task, orchDir);
  log.info("dispatch.delivering", { target: entry.key, handle: entry.key });
  reportTaskDelivery(options, entry, task, orchDir, await options.deliver(entry.key, prompt, dispatchId));
}

function taskEvent(here: Here, orchDir: OrchDir, entry: PresenceEntry, task: TaskRec, oldState: TaskState, newState: TaskState, lastError?: string): NotifyEvent {
  const view = agentView(orchDir, entry.key);
  const space = task.scopeSpaceId ?? undefined;
  const name = view?.name ?? null;
  return {
    type: "task",
    // Cq4: the lifecycle/result event belongs to the enqueuer, not the runner.
    key: task.enqueuedBy,
    // A task is held by this orchd: its event names the enqueuer's host while the store holds
    // the enqueuer, and this orchd's own host once it does not.
    host: eventHost(orchDir, task.enqueuedBy) ?? here.host,
    space,
    agent: name ?? abstractAgentLabel(space ?? "space", entry.key),
    name,
    tab: null,
    model: null,
    oldState,
    newState,
    task: task.text,
    ts: task.updatedAt,
    lastError,
  };
}

function settleClaimedTasks(here: Here, orchDir: OrchDir, at: number, settings: ReturnType<WorkOptions["settings"]["current"]>, emit: (event: NotifyEvent) => void, logger: import("../../types/core.ts").Logger): void {
  const runners = runnersByAgent(orchDir, loadPresence(here, orchDir));
  for (const task of listTasks(orchDir)) {
    if (task.state !== "claimed") continue;
    const attempt = currentAttempt(task);
    if (!attempt) continue;
    const agent = runners.get(attempt.agentId)?.entry;
    // Failure closes this attempt. Scope, not the former runner, decides where
    // a retry may land; pack work therefore survives one member disappearing.
    if (!agent || agent.liveness === "dead") {
      const settled = recordTaskFailure(orchDir, at, task.id, `claiming agent ${attempt.agentId} is gone`);
      if (agent) emit(taskEvent(here, orchDir, agent, settled, task.state, settled.state, attempt.error ?? undefined));
      continue;
    }
    const status = agent.status;
    if (!statusSpeaksForTask(status, task)) continue;
    if (status?.state === "done") {
      const settled = recordTaskDone(orchDir, at, task.id, agent.result);
      deliverTaskResult(here, orchDir, at, settings, task.id, logger);
      emit(taskEvent(here, orchDir, agent, settled, task.state, settled.state));
    }
    if (status?.state === "error") settleError(here, orchDir, at, settings, task, status.lastError ?? "agent reported error", agent, emit, logger);
  }
}

export interface QuestionReaskState {
  lastAskedAt: number;
  askCount: number;
  gaveUp: boolean;
}

export interface ReaskQuestionsOptions {
  questions: readonly QuestionRow[];
  nowMs: number;
  intervalMs: number;
  limit: number;
  state: Map<string, QuestionReaskState>;
  emit: (question: QuestionRow, askCount: number, gaveUp: boolean) => void;
}

/** Decide which open questions need another asking event. The store and clock are
 * injected so this policy remains deterministic and does not sleep in its tests. */
export function reaskQuestions(options: ReaskQuestionsOptions): void {
  const pendingIds = new Set(options.questions.map((question) => question.id));
  for (const id of options.state.keys()) {
    if (!pendingIds.has(id)) options.state.delete(id);
  }
  for (const question of options.questions) {
    const previous = options.state.get(question.id);
    const current = previous ?? { lastAskedAt: question.askedAt, askCount: 1, gaveUp: false };
    options.state.set(question.id, current);
    if (current.gaveUp || options.nowMs - current.lastAskedAt < options.intervalMs) continue;
    const askCount = Math.min(current.askCount + 1, options.limit);
    const gaveUp = askCount >= options.limit;
    options.state.set(question.id, { lastAskedAt: options.nowMs, askCount, gaveUp });
    options.emit(question, askCount, gaveUp);
  }
}

function reaskEvent(orchDir: OrchDir, question: QuestionRow, nowMs: number, askCount: number, gaveUp: boolean): NotifyEvent | null {
  const status = selectAgentStatus(orchDir, question.agentId);
  if (status === undefined) return null;
  const event = askingEventFromRow(
    orchDir,
    status,
    "asking",
    askCount,
    gaveUp,
    new Date(nowMs),
  );
  return { ...event, task: `Q: ${question.question}` };
}

function settleError(here: Here, orchDir: OrchDir, at: number, settings: ReturnType<WorkOptions["settings"]["current"]>, task: TaskRec, error: string, entry: PresenceEntry, emit: (event: NotifyEvent) => void, logger: import("../../types/core.ts").Logger): void {
  // A failed attempt remains derived as failed until the next attempt INSERT.
  // Selection policy below enforces max_retries + 1 total attempts.
  const settled = recordTaskFailure(orchDir, at, task.id, error);
  // Cq4: a failure reports back too — silence is the worst outcome for the
  // orch that asked, and it may be in another pack with nothing else to read.
  deliverTaskResult(here, orchDir, at, settings, task.id, logger);
  emit(taskEvent(here, orchDir, entry, settled, task.state, settled.state, error));
}

/** Push a claimed task to its agent. The task stays this agent's until a status report
 *  settles it (done or error) or the agent dies: no timer decides it. */
async function assignTask(here: Here, options: WorkOptions, entry: PresenceEntry, task: TaskRec, emit: (event: NotifyEvent) => void): Promise<void> {
  const orchDir = orchDirAt(options.orchDir);
  try {
    await (options.dispatch ?? ((entry, task) => dispatchTask(here, options, entry, task)))(entry, task);
  } catch (error) {
    const current = requireTask(orchDir, task.id);
    settleError(here, orchDir, options.now(), options.settings.current(), current, String(error), entry, emit, options.logger);
  }
}

/** Drive the task queue: claim queued work for idle agents and settle what they finish.
 *  It emits TASK events only — presence transitions belong to `startPresenceWatch`, and
 *  deriving them here too is what published every agent transition twice. */
export async function runWorkLoop(here: Here, options: WorkOptions, getenv: Machine["getenv"]): Promise<void> {
  const orchDir = orchDirAt(options.orchDir);
  const emit = options.onEvent ?? ((event: NotifyEvent): void => {
    emitAndNotify(() => { /* noop */ }, options.settings.current().notify, event, orchDir, options.settings, options.logger, getenv);
  });
  const questionState = new Map<string, QuestionReaskState>();
  let lastSweepAt = Number.NEGATIVE_INFINITY;
  while (!options.signal?.aborted) {
    const passStartedAt = performance.now();
    const settings = options.settings.current();
    const nowMs = options.now();
    if (settings !== undefined) {
      const sweepIntervalMs = settings.retention.sweep_interval_ms;
      if (sweepIntervalMs !== undefined && nowMs - lastSweepAt >= sweepIntervalMs) {
        lastSweepAt = nowMs;
        const counts = sweepExpiredRows(here, orchDir, settings, new Date(nowMs), options.logger);
        if (Object.values(counts).some((count) => count > 0)) {
          options.logger.info("retention.swept", { ...counts });
        }
      }
      const questionSettings = settings.questions;
      if (questionSettings !== undefined) reaskQuestions({
        questions: pendingQuestions(orchDir),
        nowMs,
        intervalMs: questionSettings.renag_ms,
        limit: questionSettings.renag_limit,
        state: questionState,
        emit: (question, askCount, gaveUp) => {
          const event = reaskEvent(orchDir, question, nowMs, askCount, gaveUp);
          if (event !== null) emit(event);
        },
      });
    }
    const maxRetries = settings.queue.max_retries;
    const presence = loadPresence(here, orchDir);
    settleClaimedTasks(here, orchDir, nowMs, settings, emit, options.logger);
    const tasks = listTasks(orchDir);
    // An agent holding a claimed task has it, even before its first report: it takes no other.
    const holding = new Set(tasks.filter((task) => task.state === "claimed").map((task) => currentAttempt(task)?.agentId));
    const idle = [...presence.values()].filter(agentIdle)
      .map((entry) => runnerOf(orchDir, entry))
      .filter((runner): runner is Runner => runner !== null && !holding.has(runner.agentId));
    const claims: { entry: PresenceEntry; claimed: TaskRec }[] = [];
    for (const { entry, agentId } of idle) {
      // The facade resolves agent/pack/space eligibility from the registered
      // agent id and open pack intake. A foreign pack never sees this task.
      const task = nextQueuedTask(orchDir, agentId, maxRetries, tasks);
      const dispatchId = randomUUID();
      if (!task || !claimTask(orchDir, nowMs, task.id, agentId, dispatchId)) continue;
      const claimed = requireTask(orchDir, task.id);
      emit(taskEvent(here, orchDir, entry, claimed, task.state, claimed.state));
      claims.push({ entry, claimed });
      if (options.once || options.signal?.aborted) break;
    }
    await mapWithLimit(claims, options.settings.current().queue.dispatch_concurrency, ({ entry, claimed }) => assignTask(here, options, entry, claimed, emit));
    const assigned = claims.length;
    if (options.once) {
      settleClaimedTasks(here, orchDir, nowMs, settings, emit, options.logger);
      return;
    }
    const claimed = tasks.some((task) => task.state === "claimed");
    if (assigned === 0 && !claimed && !options.continuous) return;
    options.logger.trace("tick.work", { idle: idle.length, claimed: assigned, open: tasks.length, elapsedMs: performance.now() - passStartedAt });
    await options.wake.next(options.tickMs(), options.signal);
  }
}

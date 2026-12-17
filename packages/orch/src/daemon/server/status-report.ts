import { randomUUID } from "node:crypto";
import type { JsonRecord, Logger, OrchDir } from "../../types/core.ts";
import { registerMemoReset, storeReplaced } from "../../store/connection.ts";
import { reopenReplacedStore } from "./store-recovery.ts";
import { pendingQuestion } from "../../store/question-rows.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import type { ResultReport, StatusPatch } from "../../protocol/shapes/reports.ts";
import type { RunRecord } from "../../protocol/shapes/fleet.ts";
import { isAgentState, isRunEndState } from "../../agent-state.ts";
import { agentView } from "../../store/agent-view.ts";
import { selectAgentStatus } from "../../store/status-rows.ts";
import type { AgentStatusRow } from "../../protocol/shapes/fleet.ts";
import { selectRun, upsertRun } from "../../store/run-rows.ts";
import { selectOutboxMessage } from "../../store/outbox-rows.ts";
import { appendStatusHistory, writeResult } from "../../presence/history.ts";
import { endDeadAgents, loadPresence, probeAllProcesses, reapDeadAgentRecords, recordAgentState, recordAgentStatus, runIsSettled } from "../../presence/store.ts";
import { placeHere } from "../../process-place.ts";
import { askingEventFromRow, transitionEventFromRow } from "./status-events.ts";
import { forgetCapacity } from "./capacity.ts";
import type { ParamsOf } from "../../protocol/methods.ts";
import { takeEcho } from "../../control/echo.ts";
import { retypeOnReady } from "../../control/dispatch.ts";
import { prepareWorkerTask } from "../../worker-prompt.ts";
import { agentStatusChanged } from "./waiters.ts";
import { releaseDeadHolders } from "./command-lock-holders.ts";
import type { HereAgent } from "../../types/agent-place.ts";
import type { PlaceFreeStatusPatch } from "../../types/presence.ts";
import type { Here } from "../../protocol/shapes/host.ts";

/** Row fields a history line never repeats: the line's `ts` and its directory already say them. */
const UNLOGGED_FIELDS = new Set(["agentId", "updatedAt"]);

/** The row each agent's last history line described, so the next line holds only what moved. */
const loggedRows = new Map<OrchDir, Map<string, AgentStatusRow>>();
registerMemoReset(() => loggedRows.clear());

function changedFields(before: AgentStatusRow | undefined, after: AgentStatusRow): JsonRecord {
  const old = new Map<string, unknown>(before === undefined ? [] : Object.entries(before));
  const changed: JsonRecord = {};
  for (const [field, value] of Object.entries(after)) {
    if (UNLOGGED_FIELDS.has(field) || (old.has(field) && JSON.stringify(old.get(field)) === JSON.stringify(value))) continue;
    changed[field] = value;
  }
  return changed;
}

/** Append one history line when the agent's state changes: what moved since the last line, and the open question. */
function logStateChange(orchDir: OrchDir, row: AgentStatusRow, now: number): void {
  const rows = loggedRows.get(orchDir) ?? new Map<string, AgentStatusRow>();
  loggedRows.set(orchDir, rows);
  const logged = rows.get(row.agentId);
  if (logged?.state === row.state) return;
  rows.set(row.agentId, row);
  const question = row.state === "asking" ? pendingQuestion(orchDir, row.agentId)?.question : undefined;
  appendStatusHistory(row.agentId, orchDir, { ts: now, ...changedFields(logged, row), ...(question === undefined ? {} : { question }) });
}

/** A run carries the harness its agent runs on. */
function recordAdapter(orchDir: OrchDir, run: RunRecord): void {
  const view = agentView(orchDir, run.agentKey);
  if (view) run.adapter = view.harnessId;
}

function runFromRow(orchDir: OrchDir, row: AgentStatusRow, now: number): RunRecord | undefined {
  if (row.dispatchId === null || row.state === "idle") return undefined;
  const run: RunRecord = {
    dispatchId: row.dispatchId,
    agentKey: row.agentId,
    state: row.state,
    startedAt: row.startedAt ?? now,
  };
  recordAdapter(orchDir, run);
  if (row.modelId !== null) run.model = row.modelId;
  if (row.task !== null) run.task = row.task;
  if (isRunEndState(row.state) && row.finishedAt !== null) run.finishedAt = row.finishedAt;
  if (row.tokensIn !== null) run.tokensIn = row.tokensIn;
  if (row.tokensOut !== null) run.tokensOut = row.tokensOut;
  if (row.cacheRead !== null) run.cacheRead = row.cacheRead;
  if (row.cacheWrite !== null) run.cacheWrite = row.cacheWrite;
  if (row.cost !== null) run.cost = row.cost;
  if (row.turns !== null) run.turns = row.turns;
  if (row.lastError !== null) run.lastError = row.lastError;
  return run;
}

/** A harness still reports `working` while its command waits on a lock; only orchd's
 *  lock verdict ends `waiting`. Any other state (done, aborted, error) still lands. */
function lockWaitKept(orchDir: OrchDir, key: string, patch: StatusPatch): StatusPatch {
  if (patch.state !== "working" || selectAgentStatus(orchDir, key)?.state !== "waiting") return patch;
  return { ...patch, state: "waiting" };
}

/** Records an agent's status here, the one way orchd writes it. Wakes whoever waits on that agent. */
export function writeAgentStatus(here: Here, root: OrchDir, agent: HereAgent, patch: StatusPatch, now: number): ReturnType<typeof recordAgentStatus> {
  const result = recordAgentStatus(here, root, agent, patch, now);
  agentStatusChanged(agent.id);
  return result;
}

/** Records an agent's status that names no machine, the one way orchd writes it. Wakes whoever waits on that agent. */
export function writeAgentState(here: Here, root: OrchDir, agentId: string, patch: PlaceFreeStatusPatch, now: number): ReturnType<typeof recordAgentState> {
  const result = recordAgentState(here, root, agentId, patch, now);
  agentStatusChanged(agentId);
  return result;
}

/** Whether a report for this agent was sent by a process that has since ended: its row says exited
 *  and its process is dead. A relaunched agent has a live process, so its reports are taken. */
function reportIsLate(here: Here, orchDir: OrchDir, key: string): boolean {
  const entry = loadPresence(here, orchDir).get(key);
  return entry?.status?.state === "exited" && entry.liveness === "dead";
}

export async function acceptStatusReport(here: Here, 
  orchDir: OrchDir,
  key: string,
  patch: StatusPatch,
  publish: (event: NotifyEvent) => void,
  now: number,
): Promise<{ ok: true }> {
  if (agentView(orchDir, key) === null) throw new Error(`agent ${key} does not exist`);
  // Writing a late report would bring an ended agent back as done; the monitor would then see it exit twice.
  if (reportIsLate(here, orchDir, key)) return { ok: true };
  // An agent reports to the orchd on its own host; a report about one elsewhere is refused.
  const { previous, current } = writeAgentStatus(here, orchDir, placeHere(here, orchDir, key), lockWaitKept(orchDir, key, patch), now);
  logStateChange(orchDir, current, now);
  try {
    const run = runFromRow(orchDir, current, now);
    if (run !== undefined && !runIsSettled(here, orchDir, run.dispatchId)) upsertRun(orchDir, run);
  } catch {
    // History is a bystander: a failed run write cannot reject a report.
  }
  const previousState = previous?.state;
  if (previous !== undefined && isAgentState(previousState) && isAgentState(current.state) && previousState !== current.state) {
    publish(current.state === "asking"
      ? askingEventFromRow(orchDir, current, previousState, 1, false, new Date(now))
      : transitionEventFromRow(orchDir, current, previousState, current.state, new Date(now)));
  }
  // A harness's first report says it is ready for input: a prompt typed before then is typed again.
  // The report is recorded first, so no later report of this agent comes between its parts.
  if (previous === undefined) await retypeOnReady(orchDir, placeHere(here, orchDir, key));
  return { ok: true };
}

type PromptDelivery = ParamsOf<"report-prompt">["delivery"];

/** The run an agent's launch opened and no prompt has started yet. */
function waitingRun(row: AgentStatusRow | undefined): string | null {
  return row?.startedAt === null ? row.dispatchId : null;
}

/** Whether the agent's run started and has not ended. A prompt into it is part of it. */
function runIsOpen(orchDir: OrchDir, row: AgentStatusRow | undefined): boolean {
  if (row?.dispatchId == null || row.startedAt === null) return false;
  const run = selectRun(orchDir, row.dispatchId);
  return run !== undefined && run.finishedAt === undefined && !isRunEndState(run.state);
}

/** The status a prompt the agent took opens. A dispatch binds its own id. A message, an answer, and
 *  a prompt no delivery carried into a run still open keep that run, so the run still ends. Any
 *  other prompt starts the launch run still waiting, else a run that is no dispatch of orch's. */
function promptStatus(orchDir: OrchDir, key: string, prompt: string, delivery: PromptDelivery, now: number): StatusPatch {
  const row = selectAgentStatus(orchDir, key);
  if (delivery === null ? runIsOpen(orchDir, row) : delivery.action !== "dispatch") return { state: "working", blockedMessage: null };
  return {
    state: "working",
    task: prepareWorkerTask(prompt),
    dispatchId: delivery?.id ?? waitingRun(row),
    startedAt: now,
    finishedAt: null,
    blockedMessage: null,
    lastText: null,
  };
}

/** Open the run of the prompt an agent takes at launch, which no dispatch carries: its status row
 *  holds the run's id, which a harness's status and result reports keep, and the row has no start
 *  until the agent takes the prompt. The run then outlives the agent. */
export function openLaunchRun(here: Here, orchDir: OrchDir, key: string, prompt: string, now: number): void {
  writeAgentStatus(here, orchDir, placeHere(here, orchDir, key), { dispatchId: randomUUID(), task: prepareWorkerTask(prompt), startedAt: null, finishedAt: null }, now);
}

/** The delivery a prompt orchd typed was, once the session reports taking it: that report acks it. */
function echoedDelivery(key: string, prompt: string): PromptDelivery {
  const typed = takeEcho(key, prompt);
  if (typed === undefined) return null;
  return { id: typed.id, action: typed.kind === "run" ? "dispatch" : typed.kind };
}

/** A dispatch binds the run that follows to its id, so it must be this agent's own dispatch. A
 *  message or an answer binds nothing, and an answer has no outbox row to check. */
function requireOwnDispatch(orchDir: OrchDir, key: string, delivery: NonNullable<PromptDelivery>): void {
  if (delivery.action !== "dispatch") return;
  const row = selectOutboxMessage(orchDir, delivery.id);
  const run = selectRun(orchDir, delivery.id);
  if (row === undefined || row.target !== key || row.payload.action !== "dispatch" || (run !== undefined && run.agentKey !== key)) {
    throw new Error(`delivery ${delivery.id} is not a dispatch for ${key}`);
  }
}

/** A prompt the agent took. A bridge names the delivery that carried it; a prompt orchd typed is
 *  matched to its delivery by its echo. */
export function acceptPromptReport(here: Here, orchDir: OrchDir, key: string, prompt: string, reported: PromptDelivery, publish: (event: NotifyEvent) => void, now: number): Promise<{ ok: true }> {
  const delivery = reported ?? echoedDelivery(key, prompt);
  if (delivery !== null) requireOwnDispatch(orchDir, key, delivery);
  return acceptStatusReport(here, orchDir, key, promptStatus(orchDir, key, prompt, delivery, now), publish, now);
}

export function acceptResultReport(
  orchDir: OrchDir,
  key: string,
  result: ResultReport,
  now: number,
): { ok: true } {
  if (agentView(orchDir, key) === null) throw new Error(`agent ${key} does not exist`);
  writeResult(key, orchDir, { ts: now, key, ...result });
  // A harness that never saw the dispatch id reports the result of the run its status row holds.
  const dispatchId = result.dispatchId ?? selectAgentStatus(orchDir, key)?.dispatchId ?? null;
  if (dispatchId === null) return { ok: true };
  try {
    upsertRun(orchDir, runFromResult(orchDir, dispatchId, key, result, now));
  } catch {
    // History is a bystander: a failed run write cannot reject a report.
  }
  // The run is the stored result, so a wait for it wakes after the run is written.
  agentStatusChanged(key);
  return { ok: true };
}

/** The settled run one result report describes, on top of what the run's status reports
 *  recorded: a field the result does not carry keeps the value the working run had. */
function runFromResult(orchDir: OrchDir, dispatchId: string, key: string, result: ResultReport, now: number): RunRecord {
  const recorded = selectRun(orchDir, dispatchId);
  const run: RunRecord = { ...recorded, dispatchId, agentKey: key, state: "done", startedAt: recorded?.startedAt ?? now, result: result.text };
  recordAdapter(orchDir, run);
  if (result.finishedAt !== undefined) run.finishedAt = result.finishedAt;
  if (result.task !== null && result.task !== undefined) run.task = result.task;
  if (result.model !== null && result.model !== undefined) run.model = result.model.id;
  if (result.tokens !== null && result.tokens !== undefined) {
    run.tokensIn = result.tokens.input;
    run.tokensOut = result.tokens.output;
    run.cacheRead = result.tokens.cacheRead;
    run.cacheWrite = result.tokens.cacheWrite;
  }
  if (result.cost !== null && result.cost !== undefined) run.cost = result.cost;
  if (result.turns !== null && result.turns !== undefined) run.turns = result.turns;
  return run;
}

export function startLivenessTick(here: Here, 
  orchDir: OrchDir,
  intervalMs: () => number,
  publish: (event: NotifyEvent) => void,
  logger: Logger,
  endedRowsMs: () => number,
  now: () => number,
): { pass(): void; stop(): void } {
  // An agent is alive while its harness process runs. Once it is gone its
  // exit is announced, it is ended unless it still owns a running agent, and
  // its rows leave the store `endedRowsMs` after it ended, once nothing points at
  // them; the JSONL history keeps what it did. The interval runs the pass, and
  // orchd runs it at once when it sees a process end itself. Both run on the one
  // thread, so a pass never overlaps another.
  const pass = (): void => {
    const startedAt = performance.now();
    if (storeReplaced(orchDir)) reopenReplacedStore(orchDir, logger);
    if (probeAllProcesses(here, orchDir)) forgetCapacity(orchDir);
    let exited = 0;
    for (const entry of loadPresence(here, orchDir).values()) {
      const row = entry.status;
      if (row === null || row.state === "exited" || !isAgentState(row.state)) continue;
      if (entry.liveness !== "dead") continue;
      const exitedAt = now();
      const { current: updated } = writeAgentState(here, orchDir, row.agentId, { state: "exited", finishedAt: exitedAt }, exitedAt);
      logStateChange(orchDir, updated, exitedAt);
      exited += 1;
      publish(transitionEventFromRow(orchDir, updated, row.state, "exited", new Date(exitedAt)));
    }
    releaseDeadHolders(here, orchDir);
    const ended = endDeadAgents(here, orchDir, now());
    if (ended.length > 0) logger.info("agents.ended", { agents: ended.join(",") });
    const reaped = reapDeadAgentRecords(here, orchDir, endedRowsMs(), now());
    if (reaped.length > 0) logger.info("agents.reaped", { agents: reaped.join(",") });
    logger.trace("tick.liveness", { exited, ended: ended.length, reaped: reaped.length, elapsedMs: performance.now() - startedAt });
  };
  let timer: ReturnType<typeof setTimeout>;
  const arm = (): void => {
    timer = setTimeout(() => {
      try {
        pass();
      } catch (error: unknown) {
        logger.error("tick.liveness.failed", { error: error instanceof Error ? error.message : String(error) });
      } finally {
        arm();
      }
    }, intervalMs());
    timer.unref?.();
  };
  arm();
  return { pass, stop: () => clearTimeout(timer) };
}

import type { OrchDir } from "../types/core.ts";
import { desc, eq, isNotNull, lt, max } from "drizzle-orm";
import { orm, queueWrite } from "./connection.ts";
import { runs } from "../db/schema.ts";
import { nullableJsonText, setNonNullField } from "./row-values.ts";
import type { RunRecord } from "../protocol/shapes/fleet.ts";
import { JSON_VALUE } from "../protocol/shapes/json.ts";

type RunRow = typeof runs.$inferSelect;
type RunListener = (directory: OrchDir, run: RunRecord) => void;
const runListeners = new Set<RunListener>();

export function onRunUpserted(listener: RunListener): void {
  runListeners.add(listener);
}

function rowToRun(row: RunRow): RunRecord {
  const run: RunRecord = {
    dispatchId: row.dispatchId,
    agentKey: row.agentKey,
    state: row.state,
    startedAt: row.startedAt,
  };
  setNonNullField(run, "adapter", row.adapter);
  setNonNullField(run, "model", row.model);
  setNonNullField(run, "space", row.space);
  setNonNullField(run, "task", row.task);
  setNonNullField(run, "finishedAt", row.finishedAt);
  setNonNullField(run, "tokensIn", row.tokensIn);
  setNonNullField(run, "tokensOut", row.tokensOut);
  setNonNullField(run, "cacheRead", row.cacheRead);
  setNonNullField(run, "cacheWrite", row.cacheWrite);
  setNonNullField(run, "cost", row.cost);
  setNonNullField(run, "turns", row.turns);
  const result: unknown = row.result === null ? null : JSON.parse(row.result);
  setNonNullField(run, "result", result === null ? null : JSON_VALUE.parse(result));
  setNonNullField(run, "lastError", row.lastError);
  return run;
}

/** Every column a later observation of the same dispatch may change. */
function mutableColumns(run: RunRecord) {
  return {
    agentKey: run.agentKey,
    adapter: run.adapter ?? null,
    model: run.model ?? null,
    space: run.space ?? null,
    task: run.task ?? null,
    state: run.state,
    finishedAt: run.finishedAt ?? null,
    tokensIn: run.tokensIn ?? null,
    tokensOut: run.tokensOut ?? null,
    cacheRead: run.cacheRead ?? null,
    cacheWrite: run.cacheWrite ?? null,
    cost: run.cost ?? null,
    turns: run.turns ?? null,
    result: nullableJsonText(run.result),
    lastError: run.lastError ?? null,
  };
}

/** Record one observation of a dispatch. `startedAt` is written once, on the
 *  first observation, so a later update cannot move the run's start. */
export function upsertRun(directory: OrchDir, run: RunRecord): void {
  queueWrite(directory, (db) => {
    db.insert(runs)
      .values({ dispatchId: run.dispatchId, startedAt: run.startedAt, ...mutableColumns(run) })
      .onConflictDoUpdate({ target: runs.dispatchId, set: mutableColumns(run) })
      .run();
  });
  for (const listener of runListeners) listener(directory, run);
}

/** Runs newest first, for one agent or for every agent. */
export function selectRuns(directory: OrchDir, filter: { agentKey?: string; limit?: number } = {}): RunRecord[] {
  const query = orm(directory).select().from(runs)
    .where(filter.agentKey === undefined ? undefined : eq(runs.agentKey, filter.agentKey))
    .orderBy(desc(runs.startedAt));
  const rows = filter.limit === undefined ? query.all() : query.limit(filter.limit).all();
  return rows.map(rowToRun);
}

/** The newest recorded result text per agent, in one read. A result that is
 *  not text (a run recorded a structured value) is not a presence result. */
export function latestResultTexts(directory: OrchDir): Map<string, string> {
  // sqlite pairs a bare column with the row MAX() picked, so `result` is the newest one.
  const rows = orm(directory).select({ agentKey: runs.agentKey, result: runs.result, startedAt: max(runs.startedAt) })
    .from(runs).where(isNotNull(runs.result)).groupBy(runs.agentKey).all();
  const texts = new Map<string, string>();
  for (const row of rows) {
    if (row.result === null) continue;
    const result: unknown = JSON.parse(row.result);
    if (typeof result === "string") texts.set(row.agentKey, result);
  }
  return texts;
}

/** Dispatch ids whose runs carry a result. */
export function settledDispatchIds(directory: OrchDir): Set<string> {
  return new Set(orm(directory).select({ dispatchId: runs.dispatchId }).from(runs)
    .where(isNotNull(runs.result)).all().map((row) => row.dispatchId));
}

/** The one run a dispatch id names. */
export function selectRun(directory: OrchDir, dispatchId: string): RunRecord | undefined {
  const row = orm(directory).select().from(runs).where(eq(runs.dispatchId, dispatchId)).limit(1).all()[0];
  return row === undefined ? undefined : rowToRun(row);
}

export function deleteRunsBefore(directory: OrchDir, cutoff: number): number {
  return Number(orm(directory).delete(runs).where(lt(runs.startedAt, cutoff)).run().changes);
}

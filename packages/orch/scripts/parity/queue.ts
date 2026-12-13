#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../src/orch-dir.ts";
import { closeAllStores } from "../../src/store/connection.ts";
import { ensureHarness } from "../../src/store/agent-rows.ts";
import { addTask, addTasks, cancelTask, claimTask, closePackIntake, editTask, history, listTasks, nextQueuedTask, openPackIntake, packIntakes, reapTask, recordTaskDone, recordTaskFailure, requireTask, takeOnTask, taskShouldRetry, type TaskRec } from "../../src/queue.ts";
import { printCalls, type ParityCall } from "./calls.ts";

const argument = process.argv[2];
if (argument === undefined) { console.error("usage: scripts/parity/queue.ts <orch-dir>"); process.exit(1); }
const dir = orchDirAt(resolve(argument));
ensureHarness(dir, "pi", "pi", 1);
const calls: ParityCall[] = [];
function record(fn: string, args: unknown[], run: () => unknown): void {
  try { calls.push({ fn, args, result: run() }); }
  catch (error) { calls.push({ fn, args, result: { error: error instanceof Error ? error.message : String(error) } }); }
}
record("requireTask", ["missing"], () => requireTask(dir, "missing"));
record("packIntakes", ["pack"], () => packIntakes(dir, "pack"));
record("openPackIntake", ["pack", "space", "missing", 10], () => openPackIntake(dir, "pack", "space", "missing", 10));
record("closePackIntake", ["pack", "space", "missing", 10], () => closePackIntake(dir, "pack", "space", "missing", 10));
record("addTask", ["text", {}, "missing", {}], () => addTask(dir, "text", {}, "missing", {}));
record("addTasks", [["text"], {}, "missing", {}], () => addTasks(dir, ["text"], {}, "missing", {}));
record("listTasks", [], () => listTasks(dir));
record("history", [], () => history(dir));
record("cancelTask", ["missing", "caller", {}], () => cancelTask(dir, "missing", "caller", {}));
record("editTask", ["missing", "editor", {}], () => editTask(dir, "missing", "editor", {}));
record("takeOnTask", ["missing", "taker"], () => takeOnTask(dir, "missing", "taker"));
record("reapTask", ["missing", "caller"], () => reapTask(dir, "missing", "caller"));
record("claimTask", ["missing", "agent", "dispatch"], () => claimTask(dir, "missing", "agent", "dispatch"));
record("nextQueuedTask", ["agent", 0], () => nextQueuedTask(dir, "agent", 0));
const retryTask: TaskRec = { id: "task", text: "", opts: {}, enqueuedBy: "", scopeAgentId: null, scopePackId: null, scopeSpaceId: null, createdAt: "2025-01-01T00:00:00.000Z", updatedAt: "2025-01-01T00:00:00.000Z", state: "queued", stale: false, attempts: [] };
record("taskShouldRetry", [retryTask, 0], () => taskShouldRetry(retryTask, 0));
record("recordTaskDone", ["missing"], () => recordTaskDone(dir, "missing"));
record("recordTaskFailure", ["missing", "failure"], () => recordTaskFailure(dir, "missing", "failure"));
closeAllStores();
printCalls(calls);

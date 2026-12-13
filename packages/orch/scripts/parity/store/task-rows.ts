#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import {
  agentsInTaskScope, allTasks, attemptsOf, deleteSettledTasksBefore, deleteSettledTasksOf,
  enqueueTask, insertAttempt, insertCancellation, intakesOf, openIntake, openTasksInScope,
  rescopeTask, settleAttempt, taskById, taskState, updateTask,
} from "../../../src/store/task-rows.ts";
import { endAgent, ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { NewTask, ScopeQuery } from "../../../src/types/queue.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2];
if (arg === undefined) { console.error("usage: scripts/parity/store/task-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  ensureHarness(dir, "pi", "pi", 1);
  for (const id of ["lead", "worker", "gone", "pack-a"]) {
    insertAgent(dir, { id, harnessId: "pi", host: { id: hostIdFrom("host-a"), name: "alpha", os: "linux" }, cwd: "/work", name: id, createdAt: 5 });
  }
  insertSpace(dir, "space-a", "space-a", undefined, 1);
  const tasks: NewTask[] = [
    { id: "task-space", text: "space task", opts: { priority: 1 }, enqueuedBy: "lead", scopeSpaceId: "space-a", createdAt: 10 },
    { id: "task-pack", text: "pack task", opts: null, enqueuedBy: "lead", scopePackId: "pack-a", createdAt: 20 },
    { id: "task-remove", text: "remove", opts: {}, enqueuedBy: "lead", scopeSpaceId: "space-a", createdAt: 30 },
  ];
  for (const task of tasks) enqueueTask(dir, task);
  insertAttempt(dir, "task-space", "worker", "dispatch-a", 40);
  settleAttempt(dir, "task-space", 40, 50, "done", { result: { ok: true } });
  insertCancellation(dir, "task-pack", "lead", 60);
  openIntake(dir, "pack-a", "space-a", 5);
  updateTask(dir, "task-remove", "lead", { text: "updated", opts: ["x"] });
  insertAttempt(dir, "task-remove", "gone", "dispatch-b", 70);
  settleAttempt(dir, "task-remove", 70, 80, "failed", { error: "failed" });
  endAgent(dir, "pack-a", 75, null);
  rescopeTask(dir, "task-remove", "pack-a");
  deleteSettledTasksBefore(dir, 25);
  deleteSettledTasksOf(dir, "nobody");
} else if (ormForRead(dir) === null) throw new Error(`store does not exist: ${arg}`);
const calls: ParityCall[] = [];
const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
record("taskState", ["task-space"], taskState(dir, "task-space"));
record("taskState", ["missing"], taskState(dir, "missing"));
record("taskById", ["task-space"], taskById(dir, "task-space"));
record("taskById", ["missing"], taskById(dir, "missing"));
record("agentsInTaskScope", ["task-space"], agentsInTaskScope(dir, "task-space"));
record("agentsInTaskScope", ["task-pack"], agentsInTaskScope(dir, "task-pack"));
record("agentsInTaskScope", ["missing"], agentsInTaskScope(dir, "missing"));
record("allTasks", [], allTasks(dir));
record("attemptsOf", ["task-space"], attemptsOf(dir, "task-space"));
record("attemptsOf", ["missing"], attemptsOf(dir, "missing"));
for (const query of [{ spaceId: "space-a" }, { packId: "pack-a" }, { agentId: "missing" }] satisfies ScopeQuery[]) record("openTasksInScope", [query], openTasksInScope(dir, query));
record("intakesOf", ["pack-a"], intakesOf(dir, "pack-a"));
closeAllStores(); printCalls(calls);

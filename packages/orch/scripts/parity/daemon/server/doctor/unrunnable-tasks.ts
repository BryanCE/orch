#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { enqueueTask } from "../../../../../src/store/task-rows.ts";
import { checkUnrunnableTasks } from "../../../../../src/daemon/server/doctor/unrunnable-tasks.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: unrunnable-tasks.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const now = Date.now();
enqueueTask(directory, { id: "missing-pack", text: "stale task", opts: {}, enqueuedBy: "maker", scopePackId: "missing", createdAt: 1 });
printCalls([
  call("CheckUnrunnableTasks", (at: number) => {
    const original = Date.now;
    Date.now = () => at;
    try { return checkUnrunnableTasks(directory); } finally { Date.now = original; }
  }, now),
]);
closeAllStores();

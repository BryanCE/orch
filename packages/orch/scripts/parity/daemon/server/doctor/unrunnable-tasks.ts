#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { hostIdentity } from "../../../../../src/hosts/identity.ts";
import { endAgent, ensureHarness, insertAgent } from "../../../../../src/store/agent-rows.ts";
import { enqueueTask } from "../../../../../src/store/task-rows.ts";
import { checkUnrunnableTasks } from "../../../../../src/daemon/server/doctor/unrunnable-tasks.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: unrunnable-tasks.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const now = Date.now();
const host = hostIdentity();
ensureHarness(directory, "claude", "claude");
insertAgent(directory, { id: "maker", harnessId: "claude", host, cwd: "/tmp", name: "maker", createdAt: 1 });
insertAgent(directory, { id: "pack-a", harnessId: "claude", host, cwd: "/tmp", name: "pack", createdAt: 1 });
enqueueTask(directory, { id: "ended-pack", text: "stale task", opts: {}, enqueuedBy: "maker", scopePackId: "pack-a", createdAt: 1 });
// The pack ended with the task still queued: nothing can take it, and it is old.
endAgent(directory, "pack-a", 2, null);
printCalls([
  call("CheckUnrunnableTasks", (at: number) => {
    const original = Date.now;
    Date.now = () => at;
    try { return checkUnrunnableTasks(directory); } finally { Date.now = original; }
  }, now),
]);
closeAllStores();

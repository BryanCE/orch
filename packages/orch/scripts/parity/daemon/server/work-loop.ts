#!/usr/bin/env bun
import { statusSpeaksForTask } from "../../../../src/daemon/server/work-loop.ts";
import type { TaskRec } from "../../../../src/queue.ts";
import { call, printCalls } from "../../calls.ts";

const task: TaskRec = {
  id: "task-1", text: "work", opts: {}, enqueuedBy: "lead", scopeAgentId: null, scopePackId: null,
  scopeSpaceId: null, createdAt: "1970-01-01T00:00:00.000Z", updatedAt: "1970-01-01T00:00:00.000Z",
  state: "claimed", stale: false,
  attempts: [{ since: 20, until: null, agentId: "worker-a", dispatchId: "dispatch-1", outcome: null, result: null, error: null }],
};
printCalls([
  call("statusSpeaksForTask", (status: { dispatchId?: string | null; updatedAt?: number } | null, value: TaskRec) => statusSpeaksForTask(status, value), { dispatchId: "dispatch-1", updatedAt: 20 }, task),
  call("statusSpeaksForTask", (status: { dispatchId?: string | null; updatedAt?: number } | null, value: TaskRec) => statusSpeaksForTask(status, value), { dispatchId: "other", updatedAt: 20 }, task),
  call("statusSpeaksForTask", (status: { dispatchId?: string | null; updatedAt?: number } | null, value: TaskRec) => statusSpeaksForTask(status, value), { dispatchId: null, updatedAt: 20 }, task),
  call("statusSpeaksForTask", (status: { dispatchId?: string | null; updatedAt?: number } | null, value: TaskRec) => statusSpeaksForTask(status, value), { dispatchId: "dispatch-1", updatedAt: 19 }, task),
  call("statusSpeaksForTask", (status: { dispatchId?: string | null; updatedAt?: number } | null, value: TaskRec) => statusSpeaksForTask(status, value), null, task),
]);

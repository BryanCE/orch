#!/usr/bin/env bun
/** Builds a store in a directory with orch's real writers and prints, as JSON, what each reader
 *  of `src/store/` returns from it; the Go store test in packages/orch-go compares its own reads
 *  with this output; it starts no process. Run with `bun scripts/parity/store/fixture.ts <empty directory>`. */
import { resolve } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { processStartToken } from "../../../src/process-identity.ts";
import { hereAgentIfAny } from "../../../src/process-place.ts";
import { QUESTION_OPTION } from "../../../src/protocol/bridge.ts";
import { flushPresenceHistory } from "../../../src/presence/history.ts";
import { ensureHarness, endAgent, insertAgent } from "../../../src/store/agent-rows.ts";
import { agentView, agentViews, liveAgentViews } from "../../../src/store/agent-view.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { currentProcesses, recordProcess } from "../../../src/store/interval-rows.ts";
import { acquireLease, currentLease, leaseHistory, leasesByOrch, releaseLease } from "../../../src/store/lease-rows.ts";
import { insertOutboxMessage, markOutboxDelivered, selectOpenOutboxForTarget, selectOpenOutboxTargets, selectOutboxMessage, selectPendingOutbox } from "../../../src/store/outbox-rows.ts";
import { questionById, questionOptionsOf, pendingQuestion, pendingQuestions, recordQuestion, settleQuestion } from "../../../src/store/question-rows.ts";
import { selectAgentStatus, selectAgentStatuses, mergeAgentStatus } from "../../../src/store/status-rows.ts";
import { latestResultTexts, selectRun, selectRuns, settledDispatchIds, upsertRun } from "../../../src/store/run-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import { printCalls, type ParityCall } from "../calls.ts";

/** Seeds the store in `dir` and returns every read, in the order below. Leaves the store flushed and closed. */
export function storeFixture(dir: OrchDir): ParityCall[] {
  const calls: ParityCall[] = [];
  const record = (fn: string, args: unknown[], result: unknown): void => {
    calls.push({ fn, args, result: result === undefined ? null : result });
  };

  ensureHarness(dir, "pi", "pi", 1);
  const agents: readonly { id: string; spawnedBy?: string; createdAt: number }[] = [
    { id: "lead", createdAt: 1 },
    { id: "worker-a", spawnedBy: "lead", createdAt: 2 },
    { id: "worker-b", spawnedBy: "lead", createdAt: 3 },
    { id: "gone", spawnedBy: "lead", createdAt: 4 },
  ];
  for (const agent of agents) {
    insertAgent(dir, { host: hostIdentity(), ...agent, harnessId: "pi", cwd: process.cwd(), name: agent.id });
  }
  endAgent(dir, "gone", 50, "lead");
  acquireLease(dir, "worker-a", "lead", 10);
  acquireLease(dir, "worker-b", "lead", 11);
  releaseLease(dir, "worker-b", "lead", 12);

  const here = hereAgentIfAny(dir, "worker-a");
  if (here === null) throw new Error("worker-a does not run here");
  // The recorded process is the one that ran this script: the Go test. It is alive while the script
  // reads the store and while the Go test does, so an answer that depends on a live process is the same on both sides.
  const startToken = processStartToken(process.ppid);
  if (startToken === undefined) throw new Error(`no start token for pid ${process.ppid}`);
  recordProcess(dir, here, 20, { pid: process.ppid, startToken });

  insertOutboxMessage(dir, { id: "out-1", target: "worker-a", payload: { action: "dispatch", text: "do it" }, createdAt: 30 });
  insertOutboxMessage(dir, { id: "out-2", target: "worker-a", payload: { action: "message", from: "lead", sender: "lead", text: "hello" }, createdAt: 31 });
  markOutboxDelivered(dir, "out-1");

  const firstOption = QUESTION_OPTION.parse({ id: "1", label: "First", kind: "choice" });
  const secondOption = QUESTION_OPTION.parse({ id: "2", label: "Second", kind: "choice" });
  recordQuestion(dir, { id: "q-1", agentId: "worker-a", question: "Which one?", askedAt: 40, options: [firstOption, secondOption], supersede: false });
  recordQuestion(dir, { id: "q-2", agentId: "worker-b", question: "Ready?", askedAt: 41, options: [], supersede: false });
  settleQuestion(dir, { id: "q-2", answer: "yes", answeredAt: 42 });

  mergeAgentStatus(dir, "worker-a", undefined, {
    state: "working", task: "do it", dispatchId: "run-1", startedAt: 35,
    tokens: { input: 1, output: 2, cacheRead: 3, cacheWrite: 4 }, cost: 0.5, filesTouched: ["a.ts"],
  }, 36);
  upsertRun(dir, { dispatchId: "run-0", agentKey: "worker-a", state: "done", startedAt: 5, finishedAt: 6, result: "READY", cost: 0.1 });
  upsertRun(dir, { dispatchId: "run-1", agentKey: "worker-a", state: "working", startedAt: 35, task: "do it" });

  record("agentViews", [], agentViews(dir));
  record("liveAgentViews", [], liveAgentViews(dir));
  record("agentView", ["worker-a"], agentView(dir, "worker-a"));
  record("agentView", ["nobody"], agentView(dir, "nobody"));
  record("currentProcesses", [], currentProcesses(dir));
  record("selectPendingOutbox", [1000], selectPendingOutbox(dir, 1000));
  record("selectOpenOutboxForTarget", ["worker-a"], selectOpenOutboxForTarget(dir, "worker-a"));
  record("selectOutboxMessage", ["out-1"], selectOutboxMessage(dir, "out-1"));
  record("selectOutboxMessage", ["nope"], selectOutboxMessage(dir, "nope"));
  record("selectOpenOutboxTargets", [], selectOpenOutboxTargets(dir));
  record("currentLease", ["worker-a"], currentLease(dir, "worker-a"));
  record("currentLease", ["worker-b"], currentLease(dir, "worker-b"));
  record("leaseHistory", ["worker-b"], leaseHistory(dir, "worker-b"));
  record("leasesByOrch", ["lead"], leasesByOrch(dir, "lead"));
  record("pendingQuestions", [], pendingQuestions(dir));
  record("pendingQuestion", ["worker-a"], pendingQuestion(dir, "worker-a"));
  record("questionById", ["q-2"], questionById(dir, "q-2"));
  record("questionOptionsOf", ["q-1"], questionOptionsOf(dir, "q-1"));
  record("selectAgentStatus", ["worker-a"], selectAgentStatus(dir, "worker-a"));
  record("selectAgentStatus", ["lead"], selectAgentStatus(dir, "lead"));
  record("selectAgentStatuses", [], selectAgentStatuses(dir));
  record("selectRuns", [{}], selectRuns(dir));
  record("selectRuns", [{ agentKey: "worker-a", limit: 1 }], selectRuns(dir, { agentKey: "worker-a", limit: 1 }));
  record("selectRun", ["run-0"], selectRun(dir, "run-0"));
  record("selectRun", ["nope"], selectRun(dir, "nope"));
  record("latestResultTexts", [], latestResultTexts(dir));
  record("settledDispatchIds", [], settledDispatchIds(dir));

  flushPresenceHistory();
  closeAllStores();
  return calls;
}

if (import.meta.main) {
  const dir = process.argv[2];
  if (dir === undefined) {
    console.error("usage: scripts/parity/store/fixture.ts <empty directory>");
    process.exit(1);
  }
  printCalls(storeFixture(orchDirAt(resolve(dir))));
}

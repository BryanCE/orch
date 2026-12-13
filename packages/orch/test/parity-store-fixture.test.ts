import { afterEach, describe, expect, test } from "bun:test";
import { z } from "zod";
import { storeFixture } from "../scripts/parity/store/fixture.ts";
import type { ParityCall } from "../scripts/parity/calls.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

let directory: string | undefined;

afterEach(() => {
  if (directory !== undefined) removeTempDir(directory);
  directory = undefined;
});

function fixture(): ParityCall[] {
  const dir = tempOrchDir("orch-store-fixture-");
  directory = dir;
  return storeFixture(dir);
}

function resultOf(calls: readonly ParityCall[], fn: string, args: unknown[] = []): unknown {
  const call = calls.find((entry) => entry.fn === fn && JSON.stringify(entry.args) === JSON.stringify(args));
  if (call === undefined) throw new Error(`missing fixture call ${fn}`);
  return call.result;
}

const viewsSchema = z.array(z.object({ id: z.string() }));
const leaseSchema = z.object({ orchId: z.string() });
const outboxSchema = z.array(z.object({ id: z.string() }));
const questionsSchema = z.array(z.object({ id: z.string(), options: z.array(z.object({ id: z.string() })) }));

const reads = [
  "agentViews", "liveAgentViews", "agentView", "agentView", "currentProcesses",
  "selectPendingOutbox", "selectOpenOutboxForTarget", "selectOutboxMessage", "selectOutboxMessage", "selectOpenOutboxTargets",
  "currentLease", "currentLease", "leaseHistory", "leasesByOrch", "pendingQuestions", "pendingQuestion", "questionById",
  "questionOptionsOf", "selectAgentStatus", "selectAgentStatus", "selectAgentStatuses", "selectRuns", "selectRuns", "selectRun",
  "selectRun", "latestResultTexts", "settledDispatchIds",
];

describe("store fixture", () => {
  test("returns reads in the specified order", () => {
    const calls = fixture();
    expect(calls.map((call) => call.fn)).toEqual(reads);
  });

  test("writes the ordered agent views and excludes the ended agent from live views", () => {
    const calls = fixture();
    const all = viewsSchema.parse(resultOf(calls, "agentViews"));
    const live = viewsSchema.parse(resultOf(calls, "liveAgentViews"));
    expect(all.map((view) => view.id)).toEqual(["lead", "worker-a", "worker-b", "gone"]);
    expect(live.map((view) => view.id)).toEqual(["lead", "worker-a", "worker-b"]);
  });

  test("reads active and released leases", () => {
    const calls = fixture();
    expect(leaseSchema.parse(resultOf(calls, "currentLease", ["worker-a"])).orchId).toBe("lead");
    expect(resultOf(calls, "currentLease", ["worker-b"])).toBeNull();
  });

  test("returns only open outbox messages", () => {
    const calls = fixture();
    const pending = outboxSchema.parse(resultOf(calls, "selectPendingOutbox", [1000]));
    expect(pending.map((message) => message.id)).toEqual(["out-2"]);
  });

  test("returns the pending question with both options", () => {
    const calls = fixture();
    const pending = questionsSchema.parse(resultOf(calls, "pendingQuestions"));
    expect(pending.map((question) => question.id)).toEqual(["q-1"]);
    expect(pending[0]?.options).toHaveLength(2);
  });

  test("represents a missing run as null", () => {
    const calls = fixture();
    expect(resultOf(calls, "selectRun", ["nope"])).toBeNull();
  });

  test("calls round-trip through JSON", () => {
    const calls = fixture();
    const encoded = JSON.stringify(calls);
    expect(JSON.parse(encoded)).toEqual(calls);
  });
});

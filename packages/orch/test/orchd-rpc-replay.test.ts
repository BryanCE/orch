import { afterEach, describe, expect, test } from "bun:test";
import { appendEvent, deleteEventsBefore } from "../src/store/event-rows.ts";
import { ReplayBuffer, eventLogId } from "../src/daemon/server/replay.ts";
import { registerSpawnedAgent } from "../src/store/spawn-registration.ts";
import { hostIdFrom } from "../src/host.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

import type { OrchDir } from "../src/types/core.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

type RpcEvent = Parameters<RpcServer["emit"]>[0];
type TransitionEvent = Extract<RpcEvent, { type: "transition" }>;
const fixtureAgent = mintAgentId();

function transitionEvent(overrides: Partial<TransitionEvent> = {}): TransitionEvent {
  return { host: TEST_HOST,
    type: "transition",
    key: "event",
    ts: new Date(0).toISOString(),
    agent: fixtureAgent,
    tab: "tab",
    model: "model",
    oldState: "idle",
    newState: "working",
    ...overrides,
  };
}

const dirs: OrchDir[] = [];

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-replay-");
  dirs.push(dir);
  return dir;
}

afterEach(() => {
  while (dirs.length > 0) removeTempDir(dirs.pop()!);
});

describe("orchd RPC replay buffer", () => {

  test("a linked host resumes from a place in this log, and only with events about its own agents", () => {
    const dir = fixture();
    const buffer = new ReplayBuffer(dir, Date.now, TEST_BOOT.codeHash);
    const asker = hostIdFrom("asker-host");
    const key = mintAgentId();
    registerSpawnedAgent(TEST_HERE, dir, { now: Date.now(), form: "tui", key, harnessId: "pi", placed: false, cwd: "/tmp", project: null, name: "mine", model: "", spawner: null, process: { host: TEST_HOST.id, pid: 1, startToken: null }, origin: { askedBy: asker, spawner: null } });
    const mine = transitionEvent({ key });
    buffer.push(transitionEvent({ key: "someone-else" }));
    buffer.push(mine);
    const log = eventLogId(dir, Date.now(), TEST_BOOT.codeHash);

    expect(buffer.resume({ seq: 0, log }, asker)).toEqual([{ event: mine, seq: 2 }]);
    expect(buffer.resume({ seq: 2, log }, asker)).toEqual([]);
  });

  test("a place that does not continue in this log is refused: another log, a sequence never issued, pruned events", () => {
    const dir = fixture();
    const buffer = new ReplayBuffer(dir, Date.now, TEST_BOOT.codeHash);
    const asker = hostIdFrom("asker-host");
    const log = eventLogId(dir, Date.now(), TEST_BOOT.codeHash);
    appendEvent(dir, Date.parse("2024-01-01T00:00:00.000Z"), transitionEvent({ key: "one" }));
    appendEvent(dir, Date.parse("2024-01-02T00:00:00.000Z"), transitionEvent({ key: "two" }));
    appendEvent(dir, Date.parse("2024-01-03T00:00:00.000Z"), transitionEvent({ key: "three" }));

    // Read from the store this one replaced: the numbers overlap, the log does not.
    expect(buffer.resume({ seq: 1, log: "another-store@another-build" }, asker)).toBeNull();
    // This log never issued 10.
    expect(buffer.resume({ seq: 10, log }, asker)).toBeNull();
    deleteEventsBefore(dir, Date.parse("2024-01-03T00:00:00.000Z"));
    // Event 2 was pruned after place 1 was held, and nothing says whose it was.
    expect(buffer.resume({ seq: 1, log }, asker)).toBeNull();
    expect(buffer.resume({ seq: 2, log }, asker)).toEqual([]);
  });

});

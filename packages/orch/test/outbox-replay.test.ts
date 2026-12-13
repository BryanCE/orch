import { afterEach, describe, expect, test } from "bun:test";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { drainOutbox } from "../src/daemon/server/outbox.ts";
import { insertOutboxMessage, selectPendingOutbox } from "../src/store/outbox-rows.ts";
import type { OutboxPayload } from "../src/protocol/bridge.ts";
import type { OutboxDelivery } from "../src/types/daemon.ts";
import type { OrchDir } from "../src/types/core.ts";

type DispatchPayload = Extract<OutboxPayload, { action: "dispatch" }>;
const message = (text: string): DispatchPayload => ({ action: "dispatch", text });

const tempDirs: OrchDir[] = [];

afterEach(() => {
  while (tempDirs.length > 0) removeTempDir(tempDirs.pop()!);
});

function fixture(): OrchDir {
  const orchDir = tempOrchDir("orch-outbox-replay-");
  tempDirs.push(orchDir);
  return orchDir;
}

describe("outbox restart replay", () => {
  test("replays failed messages after restart without duplicates", async () => {
    const orchDir = fixture();
    insertOutboxMessage(orchDir, {
      id: "one",
      target: "message:one",
      payload: message("first"),
      createdAt: Date.parse("2026-01-01T00:00:00.000Z"),
    });
    insertOutboxMessage(orchDir, {
      id: "two",
      target: "message:two",
      payload: message("second"),
      createdAt: Date.parse("2026-01-01T00:00:01.000Z"),
    });

    let now = 1_000;
    const calls: string[] = [];
    const deliveredIds: string[] = [];
    const crashedDaemon = {
      deliver: (target: string) => {
        calls.push(target);
        return Promise.resolve<OutboxDelivery>("failed");
      },
      now: () => now,
      maxAttempts: 5,
    };

    expect(await drainOutbox(orchDir, crashedDaemon)).toEqual({ retried: 2, awaiting: 0 });
    expect(selectPendingOutbox(orchDir, now)).toHaveLength(0);

    // A restarted daemon scans the same persisted SQLite outbox after backoff.
    now = 2_001;
    const restartedDaemon = {
      deliver: (target: string) => {
        calls.push(target);
        deliveredIds.push(target);
        return Promise.resolve<OutboxDelivery>("acked");
      },
      now: () => now,
      maxAttempts: 5,
    };
    expect(await drainOutbox(orchDir, restartedDaemon)).toEqual({ retried: 0, awaiting: 0 });
    expect(deliveredIds).toEqual(["message:one", "message:two"]);

    expect(await drainOutbox(orchDir, restartedDaemon)).toEqual({ retried: 0, awaiting: 0 });
    expect(selectPendingOutbox(orchDir, now)).toEqual([]);
    expect(new Set(deliveredIds).size).toBe(deliveredIds.length);
    expect(calls).toEqual(["message:one", "message:two", "message:one", "message:two"]);
  });
});

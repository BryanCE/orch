import { afterEach, describe, expect, test } from "bun:test";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import {
  insertOutboxMessage,
  outboxMessageState,
  selectNextOutboxAttempt,
} from "../src/store/outbox-rows.ts";
import { drainOutbox } from "../src/daemon/server/outbox.ts";
import { agentStatusChanged, outboxWaitSince, outboxWakeCount, wakeOutbox } from "../src/daemon/server/waiters.ts";
import type { OutboxPayload } from "../src/protocol/bridge.ts";
import type { OutboxDelivery, OutboxDeps } from "../src/types/daemon.ts";
import type { OrchDir } from "../src/types/core.ts";

type DispatchPayload = Extract<OutboxPayload, { action: "dispatch" }>;
const message = (text: string): DispatchPayload => ({ action: "dispatch", text });

const tempDirs: OrchDir[] = [];

afterEach(() => {
  while (tempDirs.length > 0) removeTempDir(tempDirs.pop()!);
});

function fixture(): OrchDir {
  const orchDir = tempOrchDir("orch-outbox-wake-");
  tempDirs.push(orchDir);
  return orchDir;
}

function depsWith(deliver: () => Promise<OutboxDelivery>, now: number): OutboxDeps {
  return { deliver: () => deliver(), now: () => now, maxAttempts: 10 };
}

describe("outbox wake", () => {
  test("a wake that lands before the wait is not lost", async () => {
    const seen = outboxWakeCount();
    wakeOutbox();
    expect(await outboxWaitSince(seen, undefined)).toBe(true);
  });

  test("a wake while the loop waits resumes it with no deadline", async () => {
    const seen = outboxWakeCount();
    const waiting = outboxWaitSince(seen, undefined);
    wakeOutbox();
    expect(await waiting).toBe(true);
  });

  test("a wait with no wake and a zero deadline ends false", async () => {
    expect(await outboxWaitSince(outboxWakeCount(), 0)).toBe(false);
  });

  test("an agent's status change wakes the outbox", async () => {
    const seen = outboxWakeCount();
    const waiting = outboxWaitSince(seen, undefined);
    agentStatusChanged("agent:a");
    expect(await waiting).toBe(true);
  });

  test("a row inserted while the loop waits is delivered on the wake, with no clock advance", async () => {
    const orchDir = fixture();
    const seen = outboxWakeCount();
    const waiting = outboxWaitSince(seen, undefined);
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "late", target: "agent:late", payload: message("hi") });
    wakeOutbox();
    expect(await waiting).toBe(true);
    await drainOutbox(orchDir, depsWith(() => Promise.resolve("acked"), 0));
    expect(outboxMessageState(orchDir, "late")).toBe("delivered");
  });

  test("a row whose target is not attached stays, and is delivered once the target's link attaches", async () => {
    const orchDir = fixture();
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "waits", target: "agent:a", payload: message("hi") });
    await drainOutbox(orchDir, depsWith(() => Promise.resolve("failed"), 0));
    expect(outboxMessageState(orchDir, "waits")).toBe("pending");
    expect(selectNextOutboxAttempt(orchDir, 0)).toBeGreaterThan(0);

    agentStatusChanged("agent:a");
    await drainOutbox(orchDir, depsWith(() => Promise.resolve("acked"), Number.MAX_SAFE_INTEGER));
    expect(outboxMessageState(orchDir, "waits")).toBe("delivered");
  });

  test("selectNextOutboxAttempt reports no retry when no open row waits", () => {
    const orchDir = fixture();
    expect(selectNextOutboxAttempt(orchDir, 0)).toBeUndefined();
  });
});

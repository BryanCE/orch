import { afterEach, describe, expect, test } from "bun:test";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import {
  insertOutboxMessage,
  markOutboxDelivered,
  outboxMessageUnsent,
  selectPendingOutbox,
} from "../src/store/outbox-rows.ts";
import { drainOutbox } from "../src/daemon/server/outbox.ts";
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
  const orchDir = tempOrchDir("orch-outbox-");
  tempDirs.push(orchDir);
  return orchDir;
}

describe("outbox delivery", () => {
  test("selects pending messages and delivers each message once", async () => {
    const orchDir = fixture();
    insertOutboxMessage(orchDir, { id: "one", target: "agent:one", payload: message("a"), createdAt: Date.parse("2026-01-01T00:00:00.000Z") });
    insertOutboxMessage(orchDir, { id: "two", target: "agent:two", payload: message("b"), createdAt: Date.parse("2026-01-01T00:00:01.000Z") });
    expect(selectPendingOutbox(orchDir, 0).map((message) => message.id)).toEqual(["one", "two"]);

    const delivered: string[] = [];
    const deps = { deliver: (target: string) => { delivered.push(target); return Promise.resolve<OutboxDelivery>("acked"); }, now: () => 0, maxAttempts: 5 };
    expect(await drainOutbox(orchDir, deps)).toEqual({ retried: 0, awaiting: 0 });
    expect(await drainOutbox(orchDir, deps)).toEqual({ retried: 0, awaiting: 0 });
    expect(delivered).toEqual(["agent:one", "agent:two"]);
  });

  test("checks one message's pending state without scanning the outbox", () => {
    const orchDir = fixture();
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "delivered", target: "agent:delivered", payload: message("x") });
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "pending", target: "agent:pending", payload: message("y") });
    markOutboxDelivered(orchDir, "delivered");

    expect(outboxMessageUnsent(orchDir, "delivered")).toBe(false);
    expect(outboxMessageUnsent(orchDir, "pending")).toBe(true);
    expect(outboxMessageUnsent(orchDir, "missing")).toBe(false);
  });

  test("keeps failed messages pending until their backoff expires", async () => {
    const orchDir = fixture();
    insertOutboxMessage(orchDir, { id: "retry", target: "agent:retry", payload: message("payload"), createdAt: Date.parse("2026-01-01T00:00:00.000Z") });
    let now = 1_000;
    const deps = { deliver: () => Promise.resolve<OutboxDelivery>("failed"), now: () => now, maxAttempts: 5 };

    expect(await drainOutbox(orchDir, deps)).toEqual({ retried: 1, awaiting: 0 });
    const pending = selectPendingOutbox(orchDir, now);
    expect(pending).toHaveLength(0);
    const afterFailure = selectPendingOutbox(orchDir, 1_501)[0];
    expect(afterFailure?.attempts).toBe(1);
    expect(afterFailure?.nextAttemptAt).toBe(1_500);
    now = 1_501;
    expect(await drainOutbox(orchDir, deps)).toEqual({ retried: 1, awaiting: 0 });
  });
});

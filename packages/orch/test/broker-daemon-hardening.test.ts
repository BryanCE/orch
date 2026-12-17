import type { OrchDir } from "../src/types/core.ts";
import { RPC_PARAMS } from "../src/protocol/methods.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { insertOutboxMessage, markOutboxDelivered, selectPendingOutbox } from "../src/store/outbox-rows.ts";
import { drainOutbox } from "../src/daemon/server/outbox.ts";
import type { OutboxPayload } from "../src/protocol/bridge.ts";
import type { OutboxDelivery } from "../src/types/daemon.ts";

const message = (text: string): OutboxPayload => ({ action: "dispatch", text });

const dirs: OrchDir[] = [];
afterEach(() => {
  while (dirs.length > 0) removeTempDir(dirs.pop()!);
});

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-hardening-");
  dirs.push(dir);
  return dir;
}

describe("broker daemon hardening", () => {
  test("dispatch/message validation rejects null, arrays, and non-string fields", () => {
    for (const params of [null, [], { target: null, text: "x" }, { target: "a", text: 3 }]) {
      expect(RPC_PARAMS.dispatch.safeParse(params).success).toBe(false);
    }
    expect(RPC_PARAMS.dispatch.safeParse({ target: "agent:a", text: "hello" }).success).toBe(true);
    for (const params of [null, [], { target: null, text: "x" }, { target: "a", text: 3 }]) {
      expect(RPC_PARAMS.message.safeParse(params).success).toBe(false);
    }
    expect(RPC_PARAMS.message.safeParse({ target: "agent:a", text: "hello" }).success).toBe(true);
  });

  test("ack is idempotent when the same id is acknowledged twice", () => {
    const dir = fixture();
    insertOutboxMessage(dir, { createdAt: Date.now(), id: "ack-once", target: "agent:a", payload: message("x") });
    markOutboxDelivered(dir, "ack-once");
    expect(() => markOutboxDelivered(dir, "ack-once")).not.toThrow();
    expect(selectPendingOutbox(dir, Date.now())).toEqual([]);
  });

  test("a throwing delivery is retried and does not poison later messages", async () => {
    const dir = fixture();
    insertOutboxMessage(dir, { createdAt: Date.now(), id: "throws", target: "a", payload: message("x") });
    insertOutboxMessage(dir, { createdAt: Date.now(), id: "works", target: "b", payload: message("y") });
    const delivered: string[] = [];
    const result = await drainOutbox(dir, {
      now: () => 1_000,
      maxAttempts: 5,
      deliver: (target) => {
        if (target === "a") return Promise.reject(new Error("backend down"));
        delivered.push(target);
        return Promise.resolve<OutboxDelivery>("acked");
      },
    });
    expect(result).toEqual({ retried: 1, awaiting: 0 });
    expect(delivered).toEqual(["b"]);
    expect(selectPendingOutbox(dir, 1_501).map((message) => message.id)).toEqual(["throws"]);
  });

  test("concurrent drains do not redeliver one message id", async () => {
    const dir = fixture();
    insertOutboxMessage(dir, { createdAt: Date.now(), id: "single", target: "a", payload: message("x") });
    let deliveries = 0;
    let release!: () => void;
    const blocked = new Promise<void>((resolve) => { release = resolve; });
    const deps = { now: () => 0, maxAttempts: 5, deliver: async () => { deliveries += 1; await blocked; return "acked" as const; } };
    const first = drainOutbox(dir, deps);
    await Bun.sleep(0);
    const second = drainOutbox(dir, deps);
    release();
    await Promise.all([first, second]);
    expect(deliveries).toBe(1);
  });

});

import { hostIdentity } from "../src/hosts/identity.ts";
import { describe, expect, test } from "bun:test";
import { eventState } from "../src/notify/event.ts";
import { NOTIFY_EVENT } from "../src/protocol/notify.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";

const identity = {
  key: "agent-1",
  ts: "2026-01-01T00:00:00.000Z",
  agent: "pi",
  tab: null,
  model: null,
};

const transition: NotifyEvent = { host: hostIdentity(),
  ...identity,
  type: "transition",
  oldState: "working",
  newState: "done",
  task: "finish the work",
};

const asking: NotifyEvent = { host: hostIdentity(),
  ...identity,
  type: "asking",
  oldState: "working",
  newState: "asking",
  askCount: 1,
  gaveUp: false,
};

const message: NotifyEvent = { host: hostIdentity(),
  ...identity,
  type: "message",
  newState: "message",
  dispatchId: "dispatch-1",
  mail: { id: "mail-1", from: "worker", text: "hello" },
};

const closed: NotifyEvent = { host: hostIdentity(),
  ...identity,
  type: "closed",
  oldState: "done",
  newState: "closed",
};

const task: NotifyEvent = { host: hostIdentity(),
  ...identity,
  type: "task",
  oldState: "queued",
  newState: "claimed",
  task: "run the task",
};

describe("notify events", () => {
  test("accepts every event member", () => {
    for (const event of [transition, asking, message, closed, task]) {
      expect(NOTIFY_EVENT.safeParse(event).success).toBe(true);
    }
  });

  test("rejects invalid event shapes", () => {
    expect(NOTIFY_EVENT.safeParse({ ...transition, newState: "asking" }).success).toBe(false);
    expect(NOTIFY_EVENT.safeParse({ ...asking, askCount: undefined }).success).toBe(false);
    expect(NOTIFY_EVENT.safeParse({ ...message, mail: undefined }).success).toBe(false);
    expect(NOTIFY_EVENT.safeParse({ ...identity, type: "other" }).success).toBe(false);
    expect(NOTIFY_EVENT.safeParse(identity).success).toBe(false);
  });

  test("reads agent state only from state events", () => {
    expect(eventState(transition)).toBe("done");
    expect(eventState(asking)).toBe("asking");
    expect(eventState(message)).toBeUndefined();
    expect(eventState(closed)).toBeUndefined();
    expect(eventState(task)).toBeUndefined();
  });
});

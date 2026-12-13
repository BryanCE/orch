import { call, printCalls } from "../../calls.ts";
import { isRepeatTransition } from "../../../../src/daemon/server/events.ts";
import type { NotifyEvent } from "../../../../src/protocol/notify.ts";
import { HOST_IDENTITY } from "../../../../src/protocol/shapes/host.ts";

const host = HOST_IDENTITY.parse({ id: "local", name: "Local", os: "linux" });
function transition(oldState: "idle" | "working", newState: "working" | "done", task?: string): NotifyEvent {
  return {
    type: "transition",
    key: "agent:one",
    ts: "2026-01-01T00:00:00.000Z",
    agent: "one",
    host,
    tab: null,
    model: null,
    oldState,
    newState,
    ...(task === undefined ? {} : { task }),
  };
}

const asking: NotifyEvent = {
  type: "asking",
  key: "agent:ask",
  ts: "2026-01-01T00:00:00.000Z",
  agent: "ask",
  host,
  tab: null,
  model: null,
  oldState: "working",
  newState: "asking",
  askCount: 2,
  gaveUp: false,
};
const closed: NotifyEvent = {
  type: "closed",
  key: "agent:closed",
  ts: "2026-01-01T00:00:00.000Z",
  agent: "closed",
  host,
  tab: null,
  model: null,
  oldState: "working",
  newState: "closed",
};
const task: NotifyEvent = {
  type: "task",
  key: "agent:task",
  ts: "2026-01-01T00:00:00.000Z",
  agent: "task",
  host,
  tab: null,
  model: null,
  oldState: "queued",
  newState: "claimed",
  task: "ship",
};
const harness: NotifyEvent = {
  type: "harness",
  key: "agent:harness",
  ts: "2026-01-01T00:00:00.000Z",
  agent: "harness",
  host,
  tab: null,
  model: null,
  newState: "harness",
  event: "turn-start",
  summary: "started",
};
const message: NotifyEvent = {
  type: "message",
  key: "agent:message",
  ts: "2026-01-01T00:00:00.000Z",
  agent: "message",
  host,
  tab: null,
  model: null,
  newState: "message",
  dispatchId: "dispatch",
  mail: { id: "mail", from: null, text: "hello" },
};

printCalls([
  call("isRepeatTransition", isRepeatTransition, transition("idle", "working", "naïve")),
  call("isRepeatTransition", isRepeatTransition, transition("idle", "working", "naïve")),
  call("isRepeatTransition", isRepeatTransition, transition("working", "working", "interrupt")),
  call("isRepeatTransition", isRepeatTransition, transition("idle", "working", "naïve")),
  call("isRepeatTransition", isRepeatTransition, asking),
  call("isRepeatTransition", isRepeatTransition, asking),
  call("isRepeatTransition", isRepeatTransition, closed),
  call("isRepeatTransition", isRepeatTransition, closed),
  call("isRepeatTransition", isRepeatTransition, task),
  call("isRepeatTransition", isRepeatTransition, task),
  call("isRepeatTransition", isRepeatTransition, harness),
  call("isRepeatTransition", isRepeatTransition, message),
]);

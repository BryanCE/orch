import { eventState } from "../../../src/notify/event.ts";
import type { NotifyEvent } from "../../../src/protocol/notify.ts";
import { HOST_IDENTITY } from "../../../src/protocol/shapes/host.ts";
import { call, printCalls } from "../calls.ts";

const identity = {
  key: "key",
  ts: "now",
  agent: null,
  tab: null,
  model: null,
  host: HOST_IDENTITY.parse({ id: "host", name: "host", os: "linux" }),
};
const events: NotifyEvent[] = [
  { ...identity, type: "transition", oldState: "idle", newState: "working" },
  { ...identity, type: "asking", oldState: "working", newState: "asking", askCount: 1, gaveUp: false },
  { ...identity, type: "message", newState: "message", dispatchId: "dispatch", mail: { id: "mail", from: null, text: "message" } },
  { ...identity, type: "closed", oldState: "working", newState: "closed" },
  { ...identity, type: "harness", newState: "harness", event: "event", summary: "summary" },
  { ...identity, type: "task", oldState: "queued", newState: "done", task: "task" },
];
printCalls(events.map((event) => call("eventState", eventState, event)));

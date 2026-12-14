import { call, printCalls } from "../calls.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { NotifyEvent } from "../../../src/protocol/notify.ts";
import { inWatcherScope, onMonitor, renderEventLine } from "../../../src/notify/monitor.ts";
import type { ResolvedCallerScope } from "../../../src/types/policy.ts";
import type { AgentState } from "../../../src/agent-state.ts";

const host: NotifyEvent["host"] = { id: hostIdFrom("host-a"), name: "Host A", os: "linux" };
const common = {
  key: "0123456789",
  ts: "2026-01-01T00:00:00Z",
  agent: "0123456789",
  tab: null,
  model: null,
  host,
};
const transition: NotifyEvent = { ...common, type: "transition", oldState: "idle", newState: "working" };
const message: NotifyEvent = { ...common, type: "message", newState: "message", dispatchId: "dispatch-1", mail: { id: "mail-1", from: "Zoë", text: "hello" } };
const harness: NotifyEvent = { ...common, type: "harness", newState: "harness", event: "tool", summary: "done" };
const waiting: NotifyEvent = { ...common, type: "transition", oldState: "waiting", newState: "working" };
const scope: ResolvedCallerScope = { mine: true, address: "abcdefghij" };
const states: AgentState[] = ["waiting", "working"];

/** `onMonitor` returns a predicate; a recorded call applies it to one event. */
const monitored = (on: readonly AgentState[], event: NotifyEvent): boolean => onMonitor(on)(event);

const calls = [
  call("inWatcherScope", inWatcherScope, message, { ...scope, address: "0123456789" }, null),
  call("inWatcherScope", inWatcherScope, transition, { ...scope, address: "0123456789" }, null),
  call("inWatcherScope", inWatcherScope, transition, scope, null),
  call("inWatcherScope", inWatcherScope, { ...transition, key: "not-an-id" }, scope, null),
  call("inWatcherScope", inWatcherScope, { ...transition, space: "other" }, scope, "home"),
  call("onMonitor", monitored, states, transition),
  call("onMonitor", monitored, ["waiting"], waiting),
  call("onMonitor", monitored, ["done"], message),
  call("onMonitor", monitored, ["idle"], harness),
  call("onMonitor", monitored, [], transition),
  call("renderEventLine", renderEventLine, message, null, 12),
  call("renderEventLine", renderEventLine, message, null, 0),
  call("renderEventLine", renderEventLine, transition, "pane:1", 20),
  call("renderEventLine", renderEventLine, harness, "窗口", 20),
  call("renderEventLine", renderEventLine, waiting, null, 20),
];

printCalls(calls);

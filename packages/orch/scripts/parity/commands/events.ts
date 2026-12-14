import { call, printCalls } from "../calls.ts";
import { eventAcceptor, parseEventsOptions, passesStates, renderEvent } from "../../../src/commands/events.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { NotifyEvent } from "../../../src/protocol/notify.ts";
import type { EventsOptions } from "../../../src/commands/events.ts";
import type { ResolvedCallerScope } from "../../../src/types/policy.ts";

const event: NotifyEvent = {
  key: "worker-1", ts: "2026-01-02T03:04:05.000Z", agent: "worker-1", name: "café", tab: null,
  model: null, host: { id: hostIdFrom("host-1"), name: "local", os: "linux" }, type: "transition",
  oldState: "working", newState: "done", task: "résumé",
};
const options: EventsOptions = { json: false, sinceSeq: undefined, once: false, scope: "auto", only: null, hide: null, targets: [] };
const scope: ResolvedCallerScope = { mine: true, address: "me" };
const accepts = (opts: EventsOptions, items: ReadonlySet<string>, resolved: ResolvedCallerScope, space: string | null, value: NotifyEvent) => eventAcceptor(opts, items, resolved, space)(value);
const statePasses = (opts: Pick<EventsOptions, "only" | "hide">, value: NotifyEvent) => passesStates(opts)(value);
const acceptedEvents: NotifyEvent[] = [
  { key: "me", ts: event.ts, agent: "me", tab: null, model: null, host: event.host, type: "message", newState: "message", dispatchId: "d1", mail: { id: "m1", from: "café", text: "hello" } },
  event,
  { ...event, key: "unknown" },
  { ...event, key: "worker-1", holder: "me" },
];
const calls = [
  ...acceptedEvents.map((value) => call("eventAcceptor", accepts, { ...options, targets: ["worker-1"] }, new Set(["worker-1"]), scope, null, value)),
  ...[
    { only: null, hide: null },
    { only: new Set(["done"]), hide: null },
    { only: new Set(["blocked"]), hide: null },
    { only: null, hide: new Set(["done"]) },
  ].map((filters) => call("passesStates", statePasses, filters, event)),
  ...[
    [], ["--json", "--once"], ["--since-seq", "7", "--agent", "café"], ["--all", "--only", "done,blocked", "--hide", "blocked"],
    ["--since-seq", "nope"],
  ].map((args) => call("parseEventsOptions", parseEventsOptions, args)),
  ...([
    [false, 1, 80, undefined], [true, 2, 80, undefined], [false, 3, 3, "space"], [true, 4, 80, null],
  ] satisfies [boolean, number, number, string | null | undefined][]).map(([json, seq, chars, space]) => call("renderEvent", renderEvent, event, json, seq, chars, space)),
];

printCalls(calls);

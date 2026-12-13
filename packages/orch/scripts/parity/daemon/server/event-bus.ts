import { call, printCalls } from "../../calls.ts";
import { createEventBus } from "../../../../src/daemon/server/event-bus.ts";
import { hostIdFrom } from "../../../../src/host.ts";
import type { NotifyEvent } from "../../../../src/protocol/notify.ts";

const event: NotifyEvent = { type: "closed", key: "agent-a", ts: "now", agent: "a", tab: null, model: null, host: { id: hostIdFrom("local"), name: "local", os: "linux" }, oldState: "working", newState: "closed" };
const bus = createEventBus();
bus.on(() => undefined);
const emitted = call("Emit", (value: typeof event) => bus.emit(value), event);
printCalls([call("CreateEventBus", createEventBus), emitted]);

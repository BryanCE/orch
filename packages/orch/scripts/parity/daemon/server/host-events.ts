#!/usr/bin/env bun
/** Records relaying a linked-host event with ownership resolved from the local store. */
import { relayedEvent } from "../../../../src/daemon/server/host-events.ts";
import { agentView } from "../../../../src/store/agent-view.ts";
import type { NotifyEvent } from "../../../../src/protocol/notify.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const worker = agentView(orchDir, "worker-a");
if (worker === null) throw new Error("fixture worker-a is missing");
const event: NotifyEvent = {
  type: "transition", key: "worker-a", ts: "1970-01-01T00:00:00.001Z", agent: "worker-a", name: "worker-a",
  host: worker.environment.host, tab: null, model: null, oldState: "working", newState: "done",
  spawnedBy: "untrusted", holder: "untrusted", spawnedByLabel: "untrusted",
};
printCalls([
  call("relayedEvent", (incoming: NotifyEvent) => relayedEvent(orchDir, incoming), event),
]);

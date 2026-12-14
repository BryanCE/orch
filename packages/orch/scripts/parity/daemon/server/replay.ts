#!/usr/bin/env bun
import { eventLogId, ReplayBuffer } from "../../../../src/daemon/server/replay.ts";
import type { EventLogPlace } from "../../../../src/protocol/event-log-place.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const log = eventLogId(orchDir);
printCalls([
  call("eventLogId", (dir: OrchDir) => eventLogId(dir), orchDir),
  call("resume", (dir: OrchDir, place: EventLogPlace, origin: null) => new ReplayBuffer(dir).resume(place, origin), orchDir, { seq: 0, log: "other-log" }, null),
  call("resume", (dir: OrchDir, place: EventLogPlace, origin: null) => new ReplayBuffer(dir).resume(place, origin), orchDir, { seq: 1, log }, null),
  call("resume", (dir: OrchDir, place: EventLogPlace, origin: null) => new ReplayBuffer(dir).resume(place, origin), orchDir, { seq: 0, log }, null),
]);

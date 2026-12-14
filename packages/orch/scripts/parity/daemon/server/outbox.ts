#!/usr/bin/env bun
/** Records an outbox delivery using a deterministic in-process delivery callback. */
import { deliverOutboxMessage, drainOutbox } from "../../../../src/daemon/server/outbox.ts";
import type { OutboxDeps } from "../../../../src/types/daemon.ts";
import { call, callAsync, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";
import { selectOutboxMessage } from "../../../../src/store/outbox-rows.ts";

const { orchDir } = seededState();
const deps: OutboxDeps = { deliver: () => Promise.resolve("acked"), now: () => 1000, maxAttempts: 3 };
const delivered = await callAsync("deliverOutboxMessage", (id: string) => deliverOutboxMessage(orchDir, id, deps), "out-2");
printCalls([
  delivered,
  call("selectOutboxMessage", (id: string) => selectOutboxMessage(orchDir, id), "out-2"),
  await callAsync("drainOutbox", () => drainOutbox(orchDir, deps)),
]);

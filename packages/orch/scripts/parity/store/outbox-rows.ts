#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, orm } from "../../../src/store/connection.ts";
import {
  bumpOutboxAttempt, insertOutboxMessage,
  markOutboxAwaiting, markOutboxDelivered, markOutboxUndeliverable, outboxMessageOpen,
  outboxMessageState, outboxMessageUnsent, selectOpenOutboxForTarget, selectOpenOutboxTargets,
  selectOutboxByIdPrefix, selectOutboxMessage, selectPendingOutbox,
} from "../../../src/store/outbox-rows.ts";
import type { OutboxMessageInput } from "../../../src/types/store.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const dirArg = process.argv[2];
if (dirArg === undefined) { console.error("usage: scripts/parity/store/outbox-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(dirArg));
const calls: ParityCall[] = [];
const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  const seed: OutboxMessageInput[] = [
    { id: "out-a", target: "agent-a", payload: { action: "dispatch", text: "first" }, createdAt: 10 },
    { id: "out-b", target: "agent-a", payload: { action: "model", model: "m" }, createdAt: 20 },
    { id: "pre-hé", target: "agent-b", payload: { action: "abort" }, createdAt: 30 },
  ];
  for (const message of seed) insertOutboxMessage(dir, message);
  markOutboxAwaiting(dir, "out-b");
  markOutboxDelivered(dir, "pre-hé");
  bumpOutboxAttempt(dir, "out-a", 40);
  insertOutboxMessage(dir, { id: "out-c", target: "agent-c", payload: { action: "abort" }, createdAt: 50 });
  markOutboxUndeliverable(dir, "out-c");
  orm(dir);
}
record("selectPendingOutbox", [35], selectPendingOutbox(dir, 35));
record("selectOpenOutboxForTarget", ["agent-a"], selectOpenOutboxForTarget(dir, "agent-a"));
record("selectOutboxByIdPrefix", ["pre-"], selectOutboxByIdPrefix(dir, "pre-"));
record("selectOpenOutboxTargets", [], selectOpenOutboxTargets(dir));
record("selectOutboxMessage", ["out-a"], selectOutboxMessage(dir, "out-a"));
record("selectOutboxMessage", ["missing"], selectOutboxMessage(dir, "missing"));
record("outboxMessageState", ["out-b"], outboxMessageState(dir, "out-b"));
record("outboxMessageState", ["missing"], outboxMessageState(dir, "missing"));
record("outboxMessageUnsent", ["out-a"], outboxMessageUnsent(dir, "out-a"));
record("outboxMessageOpen", ["out-b"], outboxMessageOpen(dir, "out-b"));
record("selectPendingOutbox", [100], selectPendingOutbox(dir, 100));
closeAllStores();
printCalls(calls);

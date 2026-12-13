#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import { lockHolder, releaseCommandLocks, selectCommandLocks, takeCommandLocks } from "../../../src/store/command-lock-rows.ts";
import type { CommandLockRow } from "../../../src/store/command-lock-rows.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2];
if (arg === undefined) { console.error("usage: scripts/parity/store/command-lock-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  const rows: CommandLockRow[] = [
    { pattern: "*.ts", hostId: hostIdFrom("host-a"), pid: 101, startToken: "token-a", agentId: null, command: "test", acquiredAt: 10 },
    { pattern: "*.go", hostId: hostIdFrom("host-b"), pid: 202, startToken: null, agentId: null, command: "vet", acquiredAt: 20 },
  ];
  takeCommandLocks(dir, rows, []);
  releaseCommandLocks(dir, { host: hostIdFrom("host-b"), pid: 202, startToken: null });
} else if (ormForRead(dir) === null) throw new Error(`store does not exist: ${arg}`);
const calls: ParityCall[] = [];
for (const patterns of [["*.ts", "*.go"], ["*.rs"], []]) calls.push({ fn: "selectCommandLocks", args: [patterns], result: selectCommandLocks(dir, patterns) });
const held = selectCommandLocks(dir, ["*.ts"])[0];
if (held !== undefined) calls.push({ fn: "lockHolder", args: [held], result: lockHolder(held) });
closeAllStores(); printCalls(calls);

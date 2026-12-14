#!/usr/bin/env bun
/** Seeds two command locks in `dir` with orch's store writer, one held by this process and one by a
 *  process that is gone, and prints, as JSON, what `holderIsDead` says of each and what
 *  `releaseDeadHolders` leaves locked. The Go test in packages/orch-go compares its own functions with
 *  this output. Run with `bun scripts/parity/daemon/server/command-lock-holders.ts <empty directory>`. */
import { resolve } from "node:path";
import { hostedHere } from "../../../../src/local-process.ts";
import { holderIsDead, releaseDeadHolders } from "../../../../src/daemon/server/command-lock-holders.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { processStartToken } from "../../../../src/process-identity.ts";
import { closeAllStores } from "../../../../src/store/connection.ts";
import { selectAllCommandLocks, takeCommandLocks, type CommandLockRow } from "../../../../src/store/command-lock-rows.ts";
import { printCalls, type ParityCall } from "../../calls.ts";

const arg = process.argv[2];
if (arg === undefined) throw new Error("usage: scripts/parity/daemon/server/command-lock-holders.ts <empty directory>");
const dir = orchDirAt(resolve(arg));

const startToken = processStartToken(process.pid);
if (startToken === undefined) throw new Error(`no start token for pid ${process.pid}`);
const live = hostedHere(process.pid, startToken);
const gone = hostedHere(999999, null);

const rows: CommandLockRow[] = [
  { pattern: "live-holder", hostId: live.host, pid: live.pid, startToken: live.startToken, agentId: null, command: "test", acquiredAt: 1 },
  { pattern: "dead-holder", hostId: gone.host, pid: gone.pid, startToken: gone.startToken, agentId: null, command: "test", acquiredAt: 2 },
];
takeCommandLocks(dir, rows, []);

const calls: ParityCall[] = [];
for (const row of selectAllCommandLocks(dir)) {
  calls.push({ fn: "holderIsDead", args: [row.pattern], result: holderIsDead(dir, row) });
}
releaseDeadHolders(dir);
const remaining = selectAllCommandLocks(dir).map((row) => row.pattern).sort();
calls.push({ fn: "releaseDeadHolders", args: [], result: remaining });

closeAllStores();
printCalls(calls);

#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { insertOrchPair, orchPair, pairedOrchIds } from "../../../src/store/orch-pair-rows.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { call, printCalls, type ParityCall } from "../calls.ts";

const arg = process.argv[2];
if (arg === undefined) { console.error("usage: scripts/parity/store/orch-pair-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg));
const calls: ParityCall[] = [];
const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
if (!process.argv.includes("--read-only")) {
  ensureHarness(dir, "pi", "pi", 1);
  for (const id of ["lead-a", "lead-b", "lead-c"]) {
    insertAgent(dir, { id, harnessId: "pi", host: { id: hostIdFrom("host-a"), name: "alpha", os: "linux" }, cwd: "/work", name: id, createdAt: 5 });
  }
  insertOrchPair(dir, { low: "lead-a", high: "lead-b" }, 10);
  insertOrchPair(dir, { low: "lead-a", high: "lead-c" }, 20);
  insertOrchPair(dir, { low: "lead-b", high: "lead-c" }, 30);
}
calls.push(call("orchPair", orchPair, "lead-b", "lead-a"));
calls.push(call("orchPair", orchPair, "same", "same"));
record("pairedOrchIds", ["lead-a"], pairedOrchIds(dir, "lead-a"));
record("pairedOrchIds", ["lead-b"], pairedOrchIds(dir, "lead-b"));
record("pairedOrchIds", ["missing"], pairedOrchIds(dir, "missing"));
closeAllStores();
printCalls(calls);

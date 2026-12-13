#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import { isWorkerAgent, setWorker } from "../../../src/store/worker-rows.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2];
if (arg === undefined) { console.error("usage: scripts/parity/store/worker-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) setWorker(dir, "agent-worker", 10);
else if (ormForRead(dir) === null) throw new Error(`store does not exist: ${arg}`);
const calls: ParityCall[] = [];
for (const agentId of ["agent-worker", "missing"]) calls.push({ fn: "isWorkerAgent", args: [agentId], result: isWorkerAgent(dir, agentId) });
closeAllStores(); printCalls(calls);

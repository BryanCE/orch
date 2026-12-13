#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import { LANE } from "../../../src/protocol/lane.ts";
import { laneOf, setLane } from "../../../src/store/lane-rows.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2];
if (arg === undefined) { console.error("usage: scripts/parity/store/lane-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  ensureHarness(dir, "pi", "pi", 1);
  insertAgent(dir, { id: "agent-lane", harnessId: "pi", host: { id: hostIdFrom("host-a"), name: "alpha", os: "linux" }, cwd: "/work", name: "lane", createdAt: 5 });
  setLane(dir, "agent-lane", 10, LANE.parse("build"));
} else if (ormForRead(dir) === null) throw new Error(`store does not exist: ${arg}`);
const calls: ParityCall[] = [];
for (const agentId of ["agent-lane", "missing"]) calls.push({ fn: "laneOf", args: [agentId], result: laneOf(dir, agentId) ?? null });
closeAllStores(); printCalls(calls);

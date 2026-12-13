#!/usr/bin/env bun
import { resolve } from "node:path";
import { getAdapter } from "../../../src/adapters/registry.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { deleteControlOutcomesBefore, insertControlOutcome } from "../../../src/store/control-outcome-rows.ts";
import type { ControlOutcomeRecord } from "../../../src/types/store.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: control-outcome-rows.ts <orch-dir>"); const dir = orchDirAt(resolve(arg));
if (!process.argv.includes("--read-only")) { const adapter = getAdapter("pi"); if (adapter === undefined) throw new Error("missing pi adapter"); ensureHarness(dir, adapter.id, adapter.id, 1); insertAgent(dir, { id: "agent-a", harnessId: adapter.id, host: { id: hostIdFrom("host-a"), name: "local", os: "linux" }, cwd: "/tmp", name: "agent-a", createdAt: 2 }); const first: ControlOutcomeRecord = { id: "outcome-a", agentId: "agent-a", command: "focus", requested: { pane: "one" }, settledAt: 10 }; const second: ControlOutcomeRecord = { id: "outcome-b", agentId: "agent-a", command: "focus", requested: { pane: "two" }, settledAt: 20, error: "failed" }; insertControlOutcome(dir, first); insertControlOutcome(dir, second); }
const calls: ParityCall[] = [{ fn: "deleteControlOutcomesBefore", args: [15], result: deleteControlOutcomesBefore(dir, 15) }, { fn: "deleteControlOutcomesBefore", args: [0], result: deleteControlOutcomesBefore(dir, 0) }]; closeAllStores(); printCalls(calls);

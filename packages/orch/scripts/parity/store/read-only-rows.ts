#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { getAdapter } from "../../../src/adapters/registry.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { readOnlyOf, setReadOnly } from "../../../src/store/read-only-rows.ts";
import type { ReadOnly } from "../../../src/policy/read-only.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: read-only-rows.ts <orch-dir>"); const dir = orchDirAt(resolve(arg));
if (!process.argv.includes("--read-only")) { const adapter = getAdapter("pi"); if (adapter === undefined) throw new Error("missing pi adapter"); ensureHarness(dir, adapter.id, adapter.id, 1); insertAgent(dir, { id: "agent-a", harnessId: adapter.id, host: { id: hostIdFrom("host-a"), name: "local", os: "linux" }, cwd: "/tmp", name: "agent-a", createdAt: 2 }); const value: ReadOnly = { out: "/tmp/output" }; setReadOnly(dir, "agent-a", 10, value); }
const calls: ParityCall[] = [{ fn: "readOnlyOf", args: ["agent-a"], result: readOnlyOf(dir, "agent-a") }, { fn: "readOnlyOf", args: ["missing"], result: readOnlyOf(dir, "missing") }]; closeAllStores(); printCalls(calls);

#!/usr/bin/env bun
import { resolve } from "node:path";
import { getAdapter } from "../../../src/adapters/registry.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { agentExtension, setExtension } from "../../../src/store/extension-rows.ts";
import type { AgentInput } from "../../../src/types/store.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: extension-rows.ts <orch-dir>"); const dir = orchDirAt(resolve(arg)); const adapter = getAdapter("pi"); if (adapter === undefined) throw new Error("missing pi adapter");
if (!process.argv.includes("--read-only")) { ensureHarness(dir, adapter.id, adapter.id, 1); const agent: AgentInput = { id: "agent-a", harnessId: adapter.id, host: { id: hostIdFrom("host-a"), name: "local", os: "linux" }, cwd: "/tmp", name: "agent-a", createdAt: 2 }; insertAgent(dir, agent); setExtension(dir, "agent-a", 3, adapter.extensions[0].id); }
const calls: ParityCall[] = [{ fn: "agentExtension", args: ["agent-a", adapter.id], result: agentExtension(dir, "agent-a", adapter) }]; closeAllStores(); printCalls(calls);

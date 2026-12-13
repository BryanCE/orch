#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../calls.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { readOnlyOf, setReadOnly } from "../../../../src/store/read-only-rows.ts";
import { ensureHarness, insertAgent } from "../../../../src/store/agent-rows.ts";
import { getAdapter } from "../../../../src/adapters/registry.ts";
import { hostIdFrom } from "../../../../src/host.ts";
import { storedHeaderContext } from "../../../../src/daemon/server/agent-policy.ts";
import { closeAllStores } from "../../../../src/store/connection.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: agent-policy.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const adapter = getAdapter("pi");
if (adapter === undefined) throw new Error("missing pi adapter");
ensureHarness(directory, adapter.id, adapter.id, 1);
insertAgent(directory, { id: "agent-a", harnessId: adapter.id, host: { id: hostIdFrom("host-a"), name: "local", os: "linux" }, cwd: "/tmp", name: "agent-a", createdAt: 2 });
setReadOnly(directory, "agent-a", 10, { out: "/tmp/output" });
const calls = [
  call("StoredHeaderContext", (agentID: string) => storedHeaderContext(directory, agentID), "agent-a"),
  call("StoredHeaderContext", (agentID: string) => storedHeaderContext(directory, agentID), "missing"),
  call("ReadOnlyOf", (agentID: string) => readOnlyOf(directory, agentID), "agent-a"),
];
closeAllStores();
printCalls(calls);

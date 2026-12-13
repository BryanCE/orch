#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { endAgent, ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { acquireLease } from "../../../src/store/lease-rows.ts";
import { isOrphan, orphanAgents } from "../../../src/policy/orphan.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: scripts/parity/policy/orphan.ts <orch-dir>");
const dir = orchDirAt(resolve(path));
const host = hostIdentity();
ensureHarness(dir, "claude", "claude");
insertAgent(dir, { id: "agent-root", harnessId: "claude", host, cwd: "/tmp", name: "root", createdAt: 1 });
insertAgent(dir, { id: "agent-free", harnessId: "claude", host, cwd: "/tmp", name: "free", spawnedBy: "agent-root", createdAt: 2 });
insertAgent(dir, { id: "agent-held", harnessId: "claude", host, cwd: "/tmp", name: "held", spawnedBy: "agent-root", createdAt: 3 });
insertAgent(dir, { id: "agent-ended", harnessId: "claude", host, cwd: "/tmp", name: "ended", spawnedBy: "agent-root", createdAt: 4 });
insertAgent(dir, { id: "agent-holder", harnessId: "claude", host, cwd: "/tmp", name: "holder", createdAt: 5 });
acquireLease(dir, "agent-held", "agent-holder", 5);
endAgent(dir, "agent-ended", 6, null);

const calls: ParityCall[] = [];
for (const id of ["agent-root", "agent-free", "agent-held"]) {
  const agent = { id, spawnedBy: id === "agent-root" ? null : "agent-root" };
  calls.push({ fn: "isOrphan", args: [agent], result: isOrphan(dir, agent) });
}
calls.push({ fn: "orphanAgents", args: [], result: orphanAgents(dir) });
printCalls(calls);
closeAllStores();

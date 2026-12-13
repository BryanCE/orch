#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { OPERATOR_HARNESS_ID } from "../../../src/identity/operator.ts";
import { getOrCreateSessionAgent, ensureHarness, insertAgent, claimAgent } from "../../../src/store/agent-rows.ts";
import { processStartToken } from "../../../src/process-identity.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { callerKindOf, requireOperator } from "../../../src/policy/caller.ts";
import { printCalls, type ParityCall } from "../calls.ts";
import type { CallerCredential } from "../../../src/protocol/shapes/caller.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: scripts/parity/policy/caller.ts <orch-dir>");
const dir = orchDirAt(resolve(path));
const host = hostIdentity();
ensureHarness(dir, "claude", "claude");
insertAgent(dir, { id: "agent-root", harnessId: "claude", host, cwd: "/tmp", name: "root", createdAt: 1 });
insertAgent(dir, { id: "agent-child", harnessId: "claude", host, cwd: "/tmp", name: "child", spawnedBy: "agent-root", createdAt: 2 });
claimAgent(dir, "agent-child", "token-child", 3);
const startToken = processStartToken(process.pid);
if (startToken === undefined) throw new Error("cannot identify parity process");
getOrCreateSessionAgent(dir, {
  pid: process.pid, startToken, harnessId: OPERATOR_HARNESS_ID,
  cwd: "/tmp", label: "operator", host, now: 4,
});

const credentials: CallerCredential[] = [
  { launch: "agent-child", session: { harnessId: "claude", sessionId: "token-child", pid: process.pid }, pid: process.pid },
  { launch: "agent-child", session: { harnessId: "claude", sessionId: "other-token", pid: process.pid }, pid: process.pid },
  { launch: "agent-root", session: null, pid: process.pid },
  { launch: null, session: { harnessId: "claude", sessionId: null, pid: process.pid }, pid: process.pid },
  { launch: null, session: null, pid: process.pid },
];
const calls: ParityCall[] = [];
for (const credential of credentials) {
  calls.push({ fn: "callerKindOf", args: [credential], result: callerKindOf(dir, credential) });
  try {
    requireOperator(dir, credential, "stop the fleet");
    calls.push({ fn: "requireOperator", args: [credential, "stop the fleet"], result: null });
  } catch (error) {
    calls.push({ fn: "requireOperator", args: [credential, "stop the fleet"], result: { error: error instanceof Error ? error.message : String(error) } });
  }
}
printCalls(calls);
closeAllStores();

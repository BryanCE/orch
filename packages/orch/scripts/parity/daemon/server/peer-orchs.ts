#!/usr/bin/env bun
import { resolve } from "node:path";
import { call, printCalls } from "../../calls.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { hostIdentity } from "../../../../src/hosts/identity.ts";
import { ensureHarness, insertAgent } from "../../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../../src/store/connection.ts";
import { insertOrchPair, orchPair } from "../../../../src/store/orch-pair-rows.ts";
import { isLeadingOrch, joinsLeadingOrchs, requirePaired } from "../../../../src/daemon/server/peer-orchs.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: peer-orchs.ts <orch-dir>");
const directory = orchDirAt(resolve(path));
const host = hostIdentity();
ensureHarness(directory, "claude", "claude");
insertAgent(directory, { id: "peer-a", harnessId: "claude", host, cwd: "/tmp", name: "peer-a", createdAt: 1 });
insertAgent(directory, { id: "peer-b", harnessId: "claude", host, cwd: "/tmp", name: "peer-b", createdAt: 2 });
insertAgent(directory, { id: "peer-child", harnessId: "claude", host, cwd: "/tmp", name: "peer-child", spawnedBy: "peer-a", createdAt: 3 });
insertOrchPair(directory, orchPair("peer-a", "peer-b"), 4);

const calls = [
  call("IsLeadingOrch", (id: string) => {
    const row = id === "peer-a" ? { kind: "session" as const, spawnedBy: null } : id === "peer-b" ? { kind: "session" as const, spawnedBy: "missing" } : { kind: "agent" as const, spawnedBy: "peer-a" };
    return isLeadingOrch(directory, row);
  }, "peer-a"),
  call("JoinsLeadingOrchs", (from: string, target: string) => joinsLeadingOrchs(directory, from, target), "peer-a", "peer-b"),
  call("JoinsLeadingOrchs", (from: string, target: string) => joinsLeadingOrchs(directory, from, target), "peer-a", "peer-child"),
  call("RequirePaired", (from: string, target: string) => { requirePaired(directory, from, target); return null; }, "peer-a", "peer-b"),
  call("RequirePaired", (from: string, target: string) => { requirePaired(directory, from, target); return null; }, "peer-a", "peer-child"),
];
closeAllStores();
printCalls(calls);

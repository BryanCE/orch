#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdentity } from "../../../../src/hosts/identity.ts";
import { ensureHarness, insertAgent } from "../../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../../src/store/connection.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { peerView } from "../../../../src/daemon/server/peer-view.ts";
import { printCalls, type ParityCall } from "../../calls.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: scripts/parity/daemon/server/peer-view.ts <orch-dir>");
const dir = orchDirAt(resolve(path));
const host = hostIdentity();
ensureHarness(dir, "claude", "claude");
insertAgent(dir, { id: "peer-root", harnessId: "claude", host, cwd: "/tmp", name: "root", createdAt: 1 });
insertAgent(dir, { id: "peer-child", harnessId: "claude", host, cwd: "/tmp", name: "child", spawnedBy: "peer-root", createdAt: 2 });
insertAgent(dir, { id: "peer-other", harnessId: "claude", host, cwd: "/tmp", name: "other", createdAt: 3 });

const calls: ParityCall[] = [];
const cases: [string, string[], boolean, string | undefined][] = [
  ["peer-root", [], true, undefined],
  ["peer-child", ["peer-root", "peer-other"], true, undefined],
  ["peer-root", ["peer-child"], false, "project"],
  ["missing-caller", ["peer-other"], false, undefined],
];
for (const [ownKey, keys, allSpaces, project] of cases) {
  calls.push({
    fn: "PeerView",
    args: [ownKey, [...keys], allSpaces, project ?? null],
    result: peerView(dir, ownKey, [...keys], allSpaces, project),
  });
}
printCalls(calls);
closeAllStores();

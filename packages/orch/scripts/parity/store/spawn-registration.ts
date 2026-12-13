#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdFrom } from "../../../src/host.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import { holderOf, environmentOf } from "../../../src/store/agent-view.ts";
import { originOf, projectOf, worktreeOf } from "../../../src/store/agent-rows.ts";
import { ensureHost, bindHostName } from "../../../src/store/host-rows.ts";
import { isWorkerAgent } from "../../../src/store/worker-rows.ts";
import { laneOf } from "../../../src/store/lane-rows.ts";
import { readOnlyOf } from "../../../src/store/read-only-rows.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import { registerHostedAgent, registerSpawnedAgent } from "../../../src/store/spawn-registration.ts";
import { placeHere } from "../../../src/process-place.ts";
import { LANE } from "../../../src/protocol/lane.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { HostIdentity } from "../../../src/protocol/shapes/host.ts";
import type { SpawnRegistration } from "../../../src/protocol/shapes/spawn.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const HERE = hostIdentity();
const HOST_B: HostIdentity = { id: hostIdFrom("host-b"), name: "beta", os: "linux" };
const HERE_PROCESS = { host: HERE.id, pid: 4242, startToken: "tok-1" };

function records(dir: OrchDir, seed: boolean): ParityCall[] {
  if (seed) {
    insertSpace(dir, "space-a", "alpha", undefined, 1);
    ensureHost(dir, HOST_B, 2);
    bindHostName(dir, "beta", HOST_B, 3);
    registerSpawnedAgent(dir, {
      form: "tui", key: "agent-one", harnessId: "claude", backendId: "tmux", placed: true, handle: "%1",
      cwd: "/work/one", project: "/work/one-proj", name: "one", space: "space-a", model: "opus", thinking: "high",
      spawner: null, extension: "pi-ext",
      worktree: { path: "/work/one-wt", branch: "one-branch", base: "main", provider: "git" },
      readOnly: { out: "/work/out-one" }, worker: true, lane: LANE.parse("build"),
      origin: { askedBy: HOST_B.id, spawner: null }, process: HERE_PROCESS, now: 10,
    } satisfies SpawnRegistration);
    registerSpawnedAgent(dir, {
      form: "oneshot", key: "agent-two", harnessId: "claude", placed: false, cwd: "/work/two", project: null,
      name: "two", model: "sonnet", spawner: "agent-one", process: { host: HERE.id, pid: 4243, startToken: null }, now: 11,
    } satisfies SpawnRegistration);
    registerSpawnedAgent(dir, {
      form: "server", key: "agent-three", harnessId: "claude", placed: false, cwd: "/work/three", project: null,
      name: "three", model: "opus", spawner: null, owner: "agent-one", readOnly: { out: null },
      process: { host: HERE.id, pid: 4244, startToken: null }, now: 12,
    } satisfies SpawnRegistration);
    registerHostedAgent(dir, {
      form: "acp", key: "agent-b", harnessId: "claude", cwd: "/work/b", project: "/work/b-proj", name: "b",
      model: "sonnet", thinking: "low", spawner: "agent-one", host: HOST_B, now: 13,
    });
  }
  const calls: ParityCall[] = [];
  const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
  for (const id of ["agent-one", "agent-two", "agent-three", "agent-b"]) {
    record("environmentOf", [id], environmentOf(dir, id));
    record("originOf", [id], originOf(dir, id));
    record("projectOf", [id], projectOf(dir, id));
    record("laneOf", [id], laneOf(dir, id));
    record("isWorkerAgent", [id], isWorkerAgent(dir, id));
    record("readOnlyOf", [id], readOnlyOf(dir, id));
    record("holderOf", [id], holderOf(dir, id));
  }
  record("worktreeOf", ["agent-one"], worktreeOf(dir, placeHere(dir, "agent-one")));
  return calls;
}

const arg = process.argv[2];
if (arg === undefined) {
  console.error("usage: scripts/parity/store/spawn-registration.ts <orch-dir> [--read-only]");
  process.exit(1);
}
const dir = orchDirAt(resolve(arg));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  records(dir, true);
} else {
  if (ormForRead(dir) === null) throw new Error(`store does not exist: ${arg}`);
}
const calls = records(dir, false);
closeAllStores();
printCalls(calls);

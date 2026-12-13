#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdFrom } from "../../../src/host.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import { ensureHarness, ensurePlexer, insertAgent } from "../../../src/store/agent-rows.ts";
import { environmentOf, paneOf } from "../../../src/store/agent-view.ts";
import { placeSession } from "../../../src/store/session-placement.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import { placeHere } from "../../../src/process-place.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { SessionAgentInput } from "../../../src/types/store.ts";
import type { HostIdentity } from "../../../src/protocol/shapes/host.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const HERE = hostIdentity();
const HOST_B: HostIdentity = { id: hostIdFrom("host-b"), name: "beta", os: "linux" };

function session(extra: Pick<SessionAgentInput, "now"> & Partial<Pick<SessionAgentInput, "plexerId" | "handle" | "space">>): SessionAgentInput {
  return { pid: 1, startToken: "tok-1", harnessId: "claude", cwd: "/work", label: "session", host: HERE, ...extra };
}

function records(dir: OrchDir, seed: boolean): ParityCall[] {
  if (seed) {
    ensureHarness(dir, "claude", "claude");
    ensurePlexer(dir, "tmux", "tmux");
    insertSpace(dir, "space-a", "alpha", undefined, 1);
    insertSpace(dir, "space-b", "beta", undefined, 2);
    insertAgent(dir, { id: "agent-one", harnessId: "claude", host: HERE, cwd: "/work/one", name: "one", createdAt: 3 });
    insertAgent(dir, { id: "agent-two", harnessId: "claude", host: HERE, cwd: "/work/two", name: "two", createdAt: 4 });
    insertAgent(dir, { id: "agent-b", harnessId: "claude", host: HOST_B, cwd: "/work/b", name: "b", createdAt: 5 });
    placeSession(dir, "agent-one", session({ plexerId: "tmux", handle: "%1", space: "space-a", now: 10 }));
    placeSession(dir, "agent-one", session({ plexerId: "zellij", handle: "%2", space: "space-b", now: 11 }));
    placeSession(dir, "agent-two", session({ space: "space-a", now: 12 }));
    placeSession(dir, "agent-two", session({ space: "space-a", now: 13 }));
    placeSession(dir, "agent-b", session({ plexerId: "tmux", handle: "%9", space: "space-b", now: 14 }));
    placeSession(dir, "agent-two", session({ now: 15 }));
  }
  const calls: ParityCall[] = [];
  const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
  record("environmentOf", ["agent-one"], environmentOf(dir, "agent-one"));
  record("environmentOf", ["agent-two"], environmentOf(dir, "agent-two"));
  record("environmentOf", ["agent-b"], environmentOf(dir, "agent-b"));
  record("paneOf", ["agent-one"], paneOf(dir, placeHere(dir, "agent-one")));
  record("paneOf", ["agent-two"], paneOf(dir, placeHere(dir, "agent-two")));
  return calls;
}

const arg = process.argv[2];
if (arg === undefined) {
  console.error("usage: scripts/parity/store/session-placement.ts <orch-dir> [--read-only]");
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

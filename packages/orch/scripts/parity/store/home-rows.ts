#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdFrom } from "../../../src/host.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, ormForRead } from "../../../src/store/connection.ts";
import { clearHome, homeHandle, recordHome } from "../../../src/store/home-rows.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { HomeSubject } from "../../../src/types/backend.ts";
import type { HostIdentity } from "../../../src/protocol/shapes/host.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const HOST: HostIdentity = { id: hostIdFrom("host-a"), name: "alpha", os: "linux" };
const space = (id: string): HomeSubject => ({ kind: "space", id });
const pack = (id: string): HomeSubject => ({ kind: "pack", id });

function records(dir: OrchDir, seed: boolean): ParityCall[] {
  if (seed) {
    insertSpace(dir, "space-a", "alpha", undefined, 1);
    insertSpace(dir, "space-b", "beta", undefined, 2);
    insertSpace(dir, "espace-é", "café", undefined, 3);
    ensureHarness(dir, "claude", "claude");
    insertAgent(dir, { id: "pack-a", harnessId: "claude", host: HOST, cwd: "/work/a", name: "pack-a", createdAt: 4 });
    recordHome(dir, space("space-a"), "tmux", "h-1", 10);
    recordHome(dir, space("space-b"), "zellij", "z-1", 11);
    recordHome(dir, pack("pack-a"), "tmux", "p-1", 12);
    recordHome(dir, space("espace-é"), "tmux", "h-2", 13);
    clearHome(dir, space("space-b"));
    recordHome(dir, space("space-b"), "tmux", "h-3", 14);
  }
  const calls: ParityCall[] = [];
  const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
  record("homeHandle", [space("space-a"), "tmux"], homeHandle(dir, space("space-a"), "tmux"));
  record("homeHandle", [space("space-a"), "zellij"], homeHandle(dir, space("space-a"), "zellij"));
  record("homeHandle", [space("space-b"), "tmux"], homeHandle(dir, space("space-b"), "tmux"));
  record("homeHandle", [space("space-b"), "zellij"], homeHandle(dir, space("space-b"), "zellij"));
  record("homeHandle", [space("espace-é"), "tmux"], homeHandle(dir, space("espace-é"), "tmux"));
  record("homeHandle", [pack("pack-a"), "tmux"], homeHandle(dir, pack("pack-a"), "tmux"));
  record("homeHandle", [pack("pack-a"), "zellij"], homeHandle(dir, pack("pack-a"), "zellij"));
  record("homeHandle", [space("pack-a"), "tmux"], homeHandle(dir, space("pack-a"), "tmux"));
  record("homeHandle", [pack("space-a"), "tmux"], homeHandle(dir, pack("space-a"), "tmux"));
  record("homeHandle", [space("missing"), "tmux"], homeHandle(dir, space("missing"), "tmux"));
  record("homeHandle", [space("space-a"), ""], homeHandle(dir, space("space-a"), ""));
  return calls;
}

const arg = process.argv[2];
if (arg === undefined) {
  console.error("usage: scripts/parity/store/home-rows.ts <orch-dir> [--read-only]");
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

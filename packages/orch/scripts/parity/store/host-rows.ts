#!/usr/bin/env bun
import { resolve } from "node:path";
import { hostIdFrom } from "../../../src/host.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores, orm } from "../../../src/store/connection.ts";
import {
  bindHostName, closeHostLink, closeOrphanedHostLinks, ensureHost, ensureHostPlexer,
  forgetHostEventCursor, hostEventCursor, hostIdOfName, hostOffline, hostPlexers,
  latestHostLink, linkedHosts, openHostLink, setHostEventCursor, touchHostLink, unbindHostName,
} from "../../../src/store/host-rows.ts";
import { ensurePlexer } from "../../../src/store/agent-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { HostIdentity } from "../../../src/protocol/shapes/host.ts";
import { printCalls, type ParityCall } from "../calls.ts";

function records(dir: OrchDir, seed: boolean): ParityCall[] {
  if (seed) {
    const first: HostIdentity = { id: hostIdFrom("host-a"), name: "alpha", os: "linux" };
    const second: HostIdentity = { id: hostIdFrom("host-b"), name: "beta", os: "windows" };
    ensureHost(dir, first, 1);
    ensureHost(dir, second, 2);
    ensurePlexer(dir, "tmux", "tmux", 1);
    ensureHostPlexer(dir, first.id, "tmux", " 1.0 ", 10);
    ensureHostPlexer(dir, first.id, "tmux", "1.0", 12);
    ensureHostPlexer(dir, first.id, "tmux", "2.0", 15);
    bindHostName(dir, "alpha-route", first, 3);
    bindHostName(dir, "beta-route", second, 4);
    bindHostName(dir, "alpha-route", second, 5);
    openHostLink(dir, first.id, 20);
    touchHostLink(dir, first.id, 22);
    closeHostLink(dir, first.id, 22);
    openHostLink(dir, second.id, 30);
    setHostEventCursor(dir, second.id, { log: "log-b", seq: 7 });
    closeOrphanedHostLinks(dir);
    setHostEventCursor(dir, first.id, { log: "log-a", seq: 4 });
    forgetHostEventCursor(dir, first.id);
    unbindHostName(dir, "beta-route");
  }
  const calls: ParityCall[] = [];
  const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
  record("hostIdOfName", ["alpha-route"], hostIdOfName(dir, "alpha-route"));
  record("hostIdOfName", ["missing"], hostIdOfName(dir, "missing"));
  record("hostEventCursor", ["host-b"], hostEventCursor(dir, hostIdFrom("host-b")));
  record("hostEventCursor", ["host-a"], hostEventCursor(dir, hostIdFrom("host-a")));
  record("latestHostLink", ["host-a"], latestHostLink(dir, hostIdFrom("host-a")));
  record("latestHostLink", ["missing"], latestHostLink(dir, hostIdFrom("missing")));
  record("hostOffline", ["host-a"], hostOffline(dir, hostIdFrom("host-a")));
  record("hostOffline", ["host-b"], hostOffline(dir, hostIdFrom("host-b")));
  record("hostOffline", ["missing"], hostOffline(dir, hostIdFrom("missing")));
  record("hostPlexers", [], hostPlexers(dir));
  record("hostPlexers", ["host-a"], hostPlexers(dir, hostIdFrom("host-a")));
  record("hostPlexers", [undefined, "tmux"], hostPlexers(dir, undefined, "tmux"));
  record("linkedHosts", [], linkedHosts(dir));
  return calls;
}

const dir = process.argv[2];
if (dir === undefined) {
  console.error("usage: scripts/parity/store/host-rows.ts <orch-dir> [--read-only]");
  process.exit(1);
}
const orchDir = orchDirAt(resolve(dir));
const readOnly = process.argv.includes("--read-only");
if (!readOnly) {
  records(orchDir, true);
} else {
  // Opening the store through the daemon's normal path also applies the schema before reads.
  orm(orchDir);
}
const calls = records(orchDir, false);
closeAllStores();
printCalls(calls);

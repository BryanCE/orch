#!/usr/bin/env bun
/** Seeds a store with orch's real lease writers and prints, as JSON, what each reader of
 *  `src/store/lease-rows.ts` returns from it, and what the writers return when they refuse: the
 *  refusals are checked before any row changes, so the read-only run makes the same calls.
 *  The Go store test in packages/orch-go compares its own calls with this output.
 *  Run with `bun scripts/parity/store/lease-rows.ts <directory> [--read-only]`. Without the flag the
 *  directory gets the seed rows first; with it the script only reads. */
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { HOST_IDENTITY } from "../../../src/protocol/shapes/host.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import {
  acquireLease, adoptLease, currentLease, expireLease, handoffLease, holdsLease, leaseHistory, leasesByOrch, openLeaseId, releaseLease,
} from "../../../src/store/lease-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import { call, printCalls, type ParityCall } from "../calls.ts";

const HOST = HOST_IDENTITY.parse({ id: "lease-host", name: "lease", os: "linux" });

/** Writes the seed rows, each with fixed times and ids, in the order they are written. */
function seed(dir: OrchDir): void {
  ensureHarness(dir, "pi", "pi", 1);
  insertAgent(dir, { host: HOST, id: "lead", harnessId: "pi", cwd: "/work/lead", name: "lead", createdAt: 1 });
  insertAgent(dir, { host: HOST, id: "worker-a", spawnedBy: "lead", harnessId: "pi", cwd: "/work/worker-a", name: "worker-a", createdAt: 2 });
  insertAgent(dir, { host: HOST, id: "worker-b", spawnedBy: "lead", harnessId: "pi", cwd: "/work/worker-b", name: "worker-b", createdAt: 3 });
  acquireLease(dir, "worker-a", "lead", 10);
  acquireLease(dir, "worker-b", "lead", 11);
  handoffLease(dir, "worker-a", "lead", "worker-b", 12, 1);
  releaseLease(dir, "worker-b", "lead", 20);
  adoptLease(dir, "worker-a", "lead", 25);
  expireLease(dir, "worker-a", 30);
  acquireLease(dir, "worker-a", "worker-b", 40);
  releaseLease(dir, "worker-a", "worker-b", 45, 5);
  acquireLease(dir, "worker-a", "lead", 50);
  acquireLease(dir, "worker-b", "worker-a", 51);
}

/** Seeds the store when `withSeed` is set, then records what every reader of `lease-rows.ts` returns,
 *  and what each refused write returns. */
function leaseFixture(dir: OrchDir, withSeed: boolean): ParityCall[] {
  if (withSeed) seed(dir);
  const calls: ParityCall[] = [];
  for (const id of ["worker-a", "worker-b", "lead", "nobody"]) {
    calls.push(call("openLeaseId", (agentId: string) => openLeaseId(dir, agentId), id));
    calls.push(call("currentLease", (agentId: string) => currentLease(dir, agentId), id));
    calls.push(call("leaseHistory", (agentId: string) => leaseHistory(dir, agentId), id));
  }
  for (const id of ["lead", "worker-a", "worker-b", "nobody"]) {
    calls.push(call("leasesByOrch", (orchId: string) => leasesByOrch(dir, orchId), id));
  }
  const holds: [string, string][] = [["worker-a", "lead"], ["worker-a", "worker-b"], ["worker-b", "worker-a"], ["lead", "lead"], ["nobody", "lead"]];
  for (const [agentId, holder] of holds) {
    calls.push(call("holdsLease", (agent: string, orchId: string) => holdsLease(dir, agent, orchId), agentId, holder));
  }

  // Each of these refuses before it writes a row: a lease already open, a fence that is not the open
  // lease, a holder that is not the open lease's, and an agent with no open lease.
  calls.push(call("acquireLease", (agentId: string, orchId: string, since: number) => acquireLease(dir, agentId, orchId, since), "worker-a", "lead", 60));
  calls.push(call("releaseLease", (agentId: string, orchId: string, until: number, fence?: number) => releaseLease(dir, agentId, orchId, until, fence), "worker-a", "lead", 60, 999));
  calls.push(call("releaseLease", (agentId: string, orchId: string, until: number, fence?: number) => releaseLease(dir, agentId, orchId, until, fence), "worker-a", "worker-b", 60));
  calls.push(call("expireLease", (agentId: string, until: number) => expireLease(dir, agentId, until), "lead", 60));
  calls.push(call("handoffLease", (agentId: string, from: string, to: string, since: number, fence?: number) => handoffLease(dir, agentId, from, to, since, fence), "worker-a", "worker-b", "lead", 60));
  calls.push(call("handoffLease", (agentId: string, from: string, to: string, since: number, fence?: number) => handoffLease(dir, agentId, from, to, since, fence), "worker-a", "lead", "worker-b", 60, 999));

  closeAllStores();
  return calls;
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  const readOnly = args.includes("--read-only");
  const dir = args.find((arg) => arg !== "--read-only");
  if (dir === undefined) {
    console.error("usage: scripts/parity/store/lease-rows.ts <directory> [--read-only]");
    process.exit(1);
  }
  printCalls(leaseFixture(orchDirAt(resolve(dir)), !readOnly));
}

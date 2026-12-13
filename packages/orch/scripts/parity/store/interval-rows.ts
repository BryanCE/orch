#!/usr/bin/env bun
/** Seeds a store with orch's real interval writers and prints, as JSON, what each reader of
 *  `src/store/interval-rows.ts` returns from it, and what the writers return when they refuse: each
 *  refusal is checked before any row changes, so the read-only run makes the same calls. The Go store
 *  test in packages/orch-go compares its own calls with this output.
 *  Run with `bun scripts/parity/store/interval-rows.ts <directory> [--read-only]`. Without the flag the
 *  directory gets the seed rows first; with it the script only reads, and it starts no process. */
import { resolve } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hereAgentIfAny } from "../../../src/process-place.ts";
import { HOST_IDENTITY } from "../../../src/protocol/shapes/host.ts";
import { ensureHarness, ensurePlexer, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores, orm, withTransaction } from "../../../src/store/connection.ts";
import {
  agentLocation, agentLocations, callerProcess, clearSpace, currentHandle, currentProcess, currentProcesses, currentSpace, currentTuning,
  endProcess, recordCallerProcessIn, recordProcess, relocateIn, setAgentPlexer, setForm, setHandle, setSpace, setTuning,
} from "../../../src/store/interval-rows.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import type { HereAgent } from "../../../src/types/agent-place.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { HostId } from "../../../src/types/host.ts";
import { call, printCalls, type ParityCall } from "../calls.ts";

/** The host the remote agent runs on: not this machine, so no agent here has a process or pane on it. */
const FAR = HOST_IDENTITY.parse({ id: "far-host", name: "far", os: "linux" });

/** The agent that runs here, or the script stops: every process, handle and plexer write needs one. */
function hereOf(dir: OrchDir, id: string): HereAgent {
  const agent = hereAgentIfAny(dir, id);
  if (agent === null) throw new Error(`${id} does not run here`);
  return agent;
}

/** Writes the seed rows, each with fixed times and ids, in the order they are written. */
function seed(dir: OrchDir): void {
  const local = hostIdentity();
  ensureHarness(dir, "pi", "pi", 1);
  ensurePlexer(dir, "tmux", "tmux", 1);
  insertAgent(dir, { host: local, id: "lead", harnessId: "pi", cwd: "/work/lead", name: "lead", createdAt: 1 });
  insertAgent(dir, { host: local, id: "worker-a", spawnedBy: "lead", harnessId: "pi", cwd: "/work/worker-a", name: "worker-a", createdAt: 2 });
  insertAgent(dir, { host: FAR, id: "remote-b", spawnedBy: "lead", harnessId: "pi", cwd: "/srv/remote-b", name: "remote-b", createdAt: 3 });
  insertSpace(dir, "space-1", "Main", undefined, 4);

  recordProcess(dir, hereOf(dir, "worker-a"), 5, { pid: 4242, startToken: "tok-a" });
  setHandle(dir, hereOf(dir, "worker-a"), 6, "pane-7");
  setAgentPlexer(dir, hereOf(dir, "worker-a"), "tmux");
  setSpace(dir, "worker-a", 7, "space-1");
  setTuning(dir, "worker-a", 8, { model: "m-1", thinking: "high" });
  setTuning(dir, "lead", 9, { model: "m-2" });
  setTuning(dir, "lead", 9, { model: "m-3", thinking: "low" });
  setForm(dir, "worker-a", 10, "tui");
  setForm(dir, "worker-a", 11, "oneshot");
  setSpace(dir, "lead", 12, "space-1");
  clearSpace(dir, "lead", 13);
  setHandle(dir, hereOf(dir, "lead"), 14, "pane-1");
  setAgentPlexer(dir, hereOf(dir, "lead"), "tmux");
  recordProcess(dir, hereOf(dir, "lead"), 15, { pid: 111, startToken: null });
  recordProcess(dir, hereOf(dir, "lead"), 17, { pid: 777, startToken: "tok-lead" });
  endProcess(dir, hereOf(dir, "lead"), 18);
  recordProcess(dir, hereOf(dir, "lead"), 19, { pid: 778, startToken: null });
  withTransaction(dir, () => relocateIn(orm(dir), "worker-a", 20, FAR.id, "/srv/worker-a"));
  withTransaction(dir, () => relocateIn(orm(dir), "lead", 21, local.id, "/work/lead-moved"));
}

/** Seeds the store when `withSeed` is set, then records what every reader of `interval-rows.ts`
 *  returns, and what each refused write returns. */
function intervalFixture(dir: OrchDir, withSeed: boolean): ParityCall[] {
  if (withSeed) seed(dir);
  const calls: ParityCall[] = [];
  calls.push(call("hostIdentity", () => hostIdentity()));
  for (const id of ["lead", "worker-a", "remote-b", "nobody"]) {
    calls.push(call("agentLocation", (agentId: string) => agentLocation(dir, agentId), id));
  }
  calls.push(call("agentLocations", () => agentLocations(dir)));
  calls.push(call("currentProcess", (agentId: string) => currentProcess(dir, hereOf(dir, agentId)), "lead"));
  for (const id of ["lead", "worker-a", "nobody"]) {
    calls.push(call("callerProcess", (agentId: string) => callerProcess(dir, agentId), id));
    calls.push(call("currentHandle", (agentId: string) => currentHandle(dir, agentId), id));
    calls.push(call("currentSpace", (agentId: string) => currentSpace(dir, agentId), id));
    calls.push(call("currentTuning", (agentId: string) => currentTuning(dir, agentId), id));
  }
  calls.push(call("currentProcesses", () => currentProcesses(dir)));

  // Each of these refuses before it writes a row: a plexer already set, and a process whose host is not
  // the host the agent's open row names.
  calls.push(call("setAgentPlexer", (agentId: string, plexerId: string) => setAgentPlexer(dir, hereOf(dir, agentId), plexerId), "lead", "tmux"));
  calls.push(call("recordCallerProcessIn", (agentId: string, host: HostId, pid: number) => withTransaction(dir, () => recordCallerProcessIn(orm(dir), hereOf(dir, agentId).id, 30, { host, pid, startToken: null })), "lead", FAR.id, 9));

  closeAllStores();
  return calls;
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  const readOnly = args.includes("--read-only");
  const dir = args.find((arg) => arg !== "--read-only");
  if (dir === undefined) {
    console.error("usage: scripts/parity/store/interval-rows.ts <directory> [--read-only]");
    process.exit(1);
  }
  printCalls(intervalFixture(orchDirAt(resolve(dir)), !readOnly));
}

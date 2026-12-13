#!/usr/bin/env bun
/** Seeds a store with orch's real writers and prints, as JSON, what each reader of `src/store/agent-view.ts`
 *  returns from it; the Go store test in packages/orch-go compares its own reads with this output.
 *  Run with `bun scripts/parity/store/agent-view.ts <directory> [--read-only]`. Without the flag the
 *  directory gets the seed rows first; with it the script only reads, and it starts no process. */
import { resolve } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hereAgentIfAny } from "../../../src/process-place.ts";
import type { AgentView } from "../../../src/protocol/shapes/fleet.ts";
import { HOST_IDENTITY } from "../../../src/protocol/shapes/host.ts";
import type { HereAgent } from "../../../src/types/agent-place.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import { ensureHarness, ensurePlexer, endAgent, insertAgent, setWorktree } from "../../../src/store/agent-rows.ts";
import {
  agentView, agentViewIndex, agentViews, environmentOf, holderOf, liveAgentViews, liveViews, onAgentRefreshed, paneOf, refreshAgent,
} from "../../../src/store/agent-view.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { acquireLease } from "../../../src/store/lease-rows.ts";
import { setAgentPlexer, setForm, setHandle, setSpace, setTuning } from "../../../src/store/interval-rows.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import { call, printCalls, type ParityCall } from "../calls.ts";

/** The host the remote agent runs on: not this machine, so no agent here has a process or pane on it. */
const FAR_HOST = HOST_IDENTITY.parse({ id: "far-host", name: "far", os: "linux" });

/** The agent that runs here, or the script stops: every pane, plexer and worktree read needs one. */
function hereOf(dir: OrchDir, id: string): HereAgent {
  const agent = hereAgentIfAny(dir, id);
  if (agent === null) throw new Error(`${id} does not run here`);
  return agent;
}

/** Writes the seed rows, each with fixed times and ids, in the order the rows are read back. */
function seed(dir: OrchDir): void {
  const local = hostIdentity();
  ensureHarness(dir, "pi", "pi", 1);
  ensurePlexer(dir, "tmux", "tmux", 1);
  insertAgent(dir, { host: local, id: "lead", harnessId: "pi", cwd: "/work/lead", name: "lead", createdAt: 1 });
  insertAgent(dir, { host: local, id: "worker-a", spawnedBy: "lead", harnessId: "pi", cwd: "/work/worker-a", name: "worker-a", label: "A", createdAt: 2 });
  insertAgent(dir, { host: FAR_HOST, id: "remote", spawnedBy: "lead", harnessId: "pi", cwd: "/srv/remote", name: "remote", createdAt: 3 });
  insertAgent(dir, { host: local, id: "gone", spawnedBy: "lead", harnessId: "pi", cwd: "/work/gone", name: "gone", createdAt: 4 });
  endAgent(dir, "gone", 50, "lead");
  acquireLease(dir, "worker-a", "lead", 10);
  acquireLease(dir, "remote", "lead", 11);
  insertSpace(dir, "space-1", "Main", undefined, 5);
  setSpace(dir, "worker-a", 12, "space-1");
  setTuning(dir, "worker-a", 13, { model: "m-1", thinking: "high" });
  setTuning(dir, "lead", 14, { model: "m-2" });
  setForm(dir, "worker-a", 15, "tui");
  setHandle(dir, hereOf(dir, "worker-a"), 16, "pane-7");
  setAgentPlexer(dir, hereOf(dir, "worker-a"), "tmux");
  setWorktree(dir, hereOf(dir, "worker-a"), { path: "/work/wt-a", branch: "orch/worker-a", base: "main", provider: "git" });
  setHandle(dir, hereOf(dir, "lead"), 17, "pane-1");
  setAgentPlexer(dir, hereOf(dir, "lead"), "tmux");
}

/** Seeds the store when `withSeed` is set, then records what every reader of `agent-view.ts` returns. */
export function agentViewFixture(dir: OrchDir, withSeed: boolean): ParityCall[] {
  if (withSeed) seed(dir);
  const calls: ParityCall[] = [];
  calls.push(call("hostIdentity", () => hostIdentity()));
  calls.push(call("agentViews", () => agentViews(dir)));
  calls.push(call("liveAgentViews", () => liveAgentViews(dir)));
  for (const id of ["worker-a", "remote", "gone", "nobody"]) {
    calls.push(call("agentView", (agentId: string) => agentView(dir, agentId), id));
  }
  calls.push(call("agentViewIndex", () => agentViewIndex(dir)));
  calls.push(call("liveViews", (index: ReadonlyMap<string, AgentView>) => liveViews(index), agentViewIndex(dir)));
  for (const id of ["worker-a", "remote", "lead", "nobody"]) {
    calls.push(call("environmentOf", (agentId: string) => environmentOf(dir, agentId), id));
  }
  for (const id of ["worker-a", "lead"]) {
    calls.push(call("paneOf", (agentId: string) => paneOf(dir, hereOf(dir, agentId)), id));
  }
  for (const id of ["worker-a", "gone", "lead"]) {
    calls.push(call("holderOf", (agentId: string) => holderOf(dir, agentId), id));
  }

  const heard: string[] = [];
  onAgentRefreshed((_orchDir, agentId) => { heard.push(agentId); });
  calls.push(call("refreshAgent", (agentId: string) => {
    heard.length = 0;
    refreshAgent(dir, agentId);
    return [...heard];
  }, "worker-a"));

  closeAllStores();
  return calls;
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  const readOnly = args.includes("--read-only");
  const dir = args.find((arg) => arg !== "--read-only");
  if (dir === undefined) {
    console.error("usage: scripts/parity/store/agent-view.ts <directory> [--read-only]");
    process.exit(1);
  }
  printCalls(agentViewFixture(orchDirAt(resolve(dir)), !readOnly));
}

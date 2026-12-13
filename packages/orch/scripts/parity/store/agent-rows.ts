#!/usr/bin/env bun
/** Seeds a store with orch's real writers and prints, as JSON, what each reader of `src/store/agent-rows.ts`
 *  returns from it, and what each refused write returns: the refusals are checked before any row changes, so
 *  the read-only run makes the same calls. The Go store test in packages/orch-go compares its own calls with
 *  this output. Run with `bun scripts/parity/store/agent-rows.ts <directory> [--read-only]`. Without the flag
 *  the directory gets the seed rows first; with it the script only reads.
 *  Every session the seed registers is ended before the readers run, and no reader prints an id a session
 *  was minted with, so the output is the same in every run. */
import { resolve } from "node:path";
import { hereAgentIfAny } from "../../../src/process-place.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { HostedProcess } from "../../../src/protocol/shapes/caller.ts";
import { HOST_IDENTITY } from "../../../src/protocol/shapes/host.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { testHost } from "../../../test/helpers/host.ts";
import type { HereAgent } from "../../../src/types/agent-place.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { AgentInput, SessionAgentInput } from "../../../src/types/store.ts";
import {
  agentById, agentHost, agentIdByProcess, agentIdBySessionToken, askingHostNames, childrenOf, claimAgent, endAgent, ensureHarness,
  ensurePlexer, getOrCreateSessionAgent, hostById, hostsRunningLiveAgents, insertAgent, isLiveAgentIdentity, liveAgents, liveProcessPids,
  originOf, packMembers, projectOf, reclaimAgent, renameAgent, setHarness, setOrigin, setProject, setWorktree, worktreeOf,
} from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { call, printCalls, type ParityCall } from "../calls.ts";

/** The host the remote agent and session run on: not this machine, so nothing here has a pane on it. */
const FAR_HOST = HOST_IDENTITY.parse({ id: "far-host", name: "far", os: "linux" });

/** The agent that runs here, or the script stops: the worktree writer and reader take a HereAgent. */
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
  insertAgent(dir, { host: local, id: "lead", harnessId: "pi", cwd: "/work/lead", name: "lead", label: "Lead", createdAt: 1 });
  insertAgent(dir, { host: local, id: "worker-a", spawnedBy: "lead", harnessId: "pi", cwd: "/work/worker-a", name: "worker-a", createdAt: 2 });
  insertAgent(dir, { host: local, id: "worker-b", spawnedBy: "lead", harnessId: "pi", cwd: "/work/worker-b", name: "worker-b", createdAt: 3 });
  insertAgent(dir, { host: FAR_HOST, id: "worker-c", spawnedBy: "lead", harnessId: "pi", cwd: "/srv/worker-c", name: "worker-c", createdAt: 4 });
  claimAgent(dir, "worker-a", "token-a", 5);
  claimAgent(dir, "worker-b", "token-b", 6);
  reclaimAgent(dir, "worker-b");
  setHarness(dir, "worker-b", "claude", 7);
  setWorktree(dir, hereOf(dir, "worker-a"), { path: "/work/wt-a", branch: "orch/worker-a", base: "main", provider: "git" });
  setOrigin(dir, "worker-b", { askedBy: FAR_HOST.id, spawner: "lead" });
  setProject(dir, "worker-a", "/work/project-1");
  setProject(dir, "worker-a", "/work/project-2");
  renameAgent(dir, "worker-b", "worker-bee");
  endAgent(dir, "worker-b", 20, "lead");

  // Sessions. Each registration mints an id, so the id is only ever an argument here, never printed.
  const first = getOrCreateSessionAgent(dir, {
    pid: 100, startToken: "start-100", sessionToken: "sess-1", harnessId: "pi", cwd: "/work/session", label: "Session",
    host: local, plexerId: "tmux", plexerVersion: "3.4", now: 30,
  }).id;
  getOrCreateSessionAgent(dir, {
    pid: 101, startToken: "start-101", sessionToken: "sess-1", harnessId: "pi", cwd: "/work/session", label: "Session 2",
    host: local, now: 31,
  });
  getOrCreateSessionAgent(dir, {
    pid: 101, startToken: "start-101", sessionToken: "sess-2", harnessId: "pi", cwd: "/work/session", label: "Session 3",
    host: local, now: 32,
  });
  getOrCreateSessionAgent(dir, {
    pid: 7, startToken: "start-r", sessionToken: "sess-2", harnessId: "pi", cwd: "/srv/session", label: "Session 3",
    host: FAR_HOST, now: 33,
  });
  const bare = getOrCreateSessionAgent(dir, {
    pid: 200, startToken: "start-200", harnessId: "pi", cwd: "/work/bare", label: "Bare", host: local, now: 34,
  }).id;
  const operator = getOrCreateSessionAgent(dir, {
    pid: 300, startToken: "start-300", harnessId: "cli", cwd: "/work/op", label: "Operator", host: local, now: 35,
  }).id;
  endAgent(dir, first, 40, null);
  endAgent(dir, bare, 41, null);
  endAgent(dir, operator, 42, null);
}

/** Seeds the store when `withSeed` is set, then records what every reader of `agent-rows.ts` returns, and
 *  what each refused write returns. The local host is the machine's own, recorded first, as agent-view does. */
export function agentRowsFixture(dir: OrchDir, withSeed: boolean): ParityCall[] {
  if (withSeed) seed(dir);
  const local = hostIdentity();
  const calls: ParityCall[] = [call("hostIdentity", () => hostIdentity())];

  for (const id of ["lead", "worker-a", "worker-b", "worker-c", "nobody"]) {
    calls.push(call("agentById", (agentId: string) => agentById(dir, agentId), id));
    calls.push(call("agentHost", (agentId: string) => agentHost(dir, agentId), id));
    calls.push(call("originOf", (agentId: string) => originOf(dir, agentId), id));
    calls.push(call("projectOf", (agentId: string) => projectOf(dir, agentId), id));
    calls.push(call("childrenOf", (agentId: string) => childrenOf(dir, agentId), id));
    calls.push(call("packMembers", (agentId: string) => packMembers(dir, agentId), id));
  }
  calls.push(call("worktreeOf", (agent: HereAgent) => worktreeOf(dir, agent), hereOf(dir, "worker-a")));
  calls.push(call("liveAgents", () => liveAgents(dir)));
  calls.push(call("askingHostNames", () => askingHostNames(dir)));
  for (const host of [hostIdFrom(local.id), FAR_HOST.id]) {
    calls.push(call("hostsRunningLiveAgents", (except: typeof host) => hostsRunningLiveAgents(dir, except), host));
    calls.push(call("liveProcessPids", (hostId: typeof host) => liveProcessPids(dir, hostId), host));
    calls.push(call("hostById", (hostId: typeof host) => hostById(dir, hostId), host));
  }
  calls.push(call("hostById", (hostId: typeof local.id) => hostById(dir, hostId), testHost("nobody-host").id));
  for (const token of ["token-a", "sess-1", "nope"]) {
    calls.push(call("agentIdBySessionToken", (sessionToken: string) => agentIdBySessionToken(dir, sessionToken), token));
  }
  calls.push(call("agentIdByProcess", (process: HostedProcess) => agentIdByProcess(dir, process), { host: local.id, pid: 200, startToken: "start-200" }));
  calls.push(call("agentIdByProcess", (process: HostedProcess) => agentIdByProcess(dir, process), { host: local.id, pid: 999, startToken: null }));
  const identities: unknown[] = [
    { id: "worker-a", label: "A", kind: "session" },
    { id: "worker-b", label: "B", kind: "session" },
    { id: "", label: "", kind: "session" },
    { id: "worker-a", label: 1, kind: "session" },
    { id: "worker-a", label: "A", kind: "agent" },
    null,
  ];
  for (const value of identities) {
    calls.push(call("isLiveAgentIdentity", (candidate: unknown) => isLiveAgentIdentity(dir, candidate), value));
  }

  // Each of these refuses before it writes a row: an id already taken, an unknown spawner or harness, a
  // claim held by someone else, a claim that is already this session's, and an agent that is not there.
  calls.push(call("insertAgent", (input: AgentInput) => insertAgent(dir, input),
    { host: local, id: "lead", harnessId: "pi", cwd: "/work/dup", name: "dup", createdAt: 60 }));
  calls.push(call("insertAgent", (input: AgentInput) => insertAgent(dir, input),
    { host: local, id: "orphan", spawnedBy: "ghost", harnessId: "pi", cwd: "/work/orphan", name: "orphan", createdAt: 61 }));
  calls.push(call("insertAgent", (input: AgentInput) => insertAgent(dir, input),
    { host: local, id: "stray", harnessId: "nope", cwd: "/work/stray", name: "stray", createdAt: 62 }));
  calls.push(call("claimAgent", (id: string, token: string, now: number) => claimAgent(dir, id, token, now), "worker-a", "token-b", 70));
  calls.push(call("claimAgent", (id: string, token: string, now: number) => claimAgent(dir, id, token, now), "worker-a", "token-a", 71));
  calls.push(call("claimAgent", (id: string, token: string, now: number) => claimAgent(dir, id, token, now), "nobody", "token-c", 72));
  calls.push(call("reclaimAgent", (id: string) => reclaimAgent(dir, id), "nobody"));
  calls.push(call("setHarness", (id: string, harnessId: string, now: number) => setHarness(dir, id, harnessId, now), "nobody", "pi", 73));
  calls.push(call("renameAgent", (id: string, name: string) => renameAgent(dir, id, name), "nobody", "ghost"));
  calls.push(call("getOrCreateSessionAgent", (input: SessionAgentInput) => getOrCreateSessionAgent(dir, input),
    { pid: 400, startToken: "start-400", harnessId: "cli", cwd: "/work/op2", label: "Op2", host: local, spawnedBy: "lead", now: 74 }));

  closeAllStores();
  return calls;
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  const readOnly = args.includes("--read-only");
  const dir = args.find((arg) => arg !== "--read-only");
  if (dir === undefined) {
    console.error("usage: scripts/parity/store/agent-rows.ts <directory> [--read-only]");
    process.exit(1);
  }
  printCalls(agentRowsFixture(orchDirAt(resolve(dir)), !readOnly));
}

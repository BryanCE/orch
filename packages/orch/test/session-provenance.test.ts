import { machineFromProcess } from "../src/machine.ts";
import { ensureHost } from "../src/store/host-rows.ts";
import { placeHere } from "../src/process-place.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { endpointPaths } from "../src/daemon/client/wire.ts";
import { sessionClaim } from "../src/daemon/client/registration.ts";
import { registerSession } from "../src/daemon/server/session-registry.ts";
import { agentById, getOrCreateSessionAgent, liveAgents } from "../src/store/agent-rows.ts";
import { recordProcess } from "../src/store/interval-rows.ts";
import { callerKindOf } from "../src/policy/caller.ts";
import { selfIdentityOf } from "../src/identity/self.ts";
import { OPERATOR_HARNESS_ID } from "../src/identity/operator.ts";
import { processStartToken } from "../src/process-identity.ts";
import { currentLease } from "../src/store/lease-rows.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { TERMINAL_CREDENTIAL, seedAgent, seedOperator } from "./helpers/agent.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

const DAEMON_TOKEN = "test-token";
const dirs: OrchDir[] = [];

beforeEach(() => { isolateOrchEnv(); });
afterEach(() => {
  closeAllStores();
  restoreOrchEnv();
  while (dirs.length) removeTempDir(dirs.pop()!);
});

function claimDir(): OrchDir {
  const directory = tempOrchDir("orch-session-provenance-");
  dirs.push(directory);
  const token = endpointPaths(directory, (name) => process.env[name]).token;
  mkdirSync(dirname(token), { recursive: true });
  writeFileSync(token, DAEMON_TOKEN, { mode: 0o600 });
  return directory;
}

/** Register this test process as a pi session, the way the pi bridge registers pi. */
async function registerPiSession(directory: OrchDir): Promise<string> {
  const claim = sessionClaim(machineFromProcess(), directory, undefined, { harness: "pi", sessionToken: "pi-session", pid: process.pid });
  return (await registerSession(TEST_HERE, directory, Date.now(), claim, DAEMON_TOKEN)).id;
}

describe("a harness session records the terminal it started in", () => {
  test("a pi typed into a registered terminal is that terminal's, and the terminal holds it", async () => {
    const directory = claimDir();
    const terminal = seedOperator(directory);
    const session = await registerPiSession(directory);
    expect(agentById(directory, session)?.spawnedBy).toBe(terminal);
    expect(agentById(directory, session)?.rootAgentId).toBe(terminal);
    expect(currentLease(directory, session)?.orchId).toBe(terminal);
  }, 30_000);

  test("a harness started outside any registered terminal is a root", async () => {
    const directory = claimDir();
    const session = await registerPiSession(directory);
    expect(agentById(directory, session)?.spawnedBy).toBeNull();
    expect(currentLease(directory, session)).toBeNull();
  }, 30_000);
});

/** The runner's parent process, with its real start token: the process the runner was started inside. */
function runnerParent(): { pid: number; startToken: string } {
  const startToken = processStartToken(process.ppid);
  if (startToken === undefined) throw new Error(`no start token for the runner's parent pid ${process.ppid}`);
  return { pid: process.ppid, startToken };
}

/** A spawned worker whose live process is the runner's parent, so the runner descends from it. */
function seedEnclosingWorker(directory: OrchDir): string {
  const host = TEST_HOST;
  seedAgent("worker01", {}, directory);
  ensureHost(directory, host, Date.now());
  recordProcess(directory, placeHere(TEST_HERE, directory, "worker01"), Date.now(), {  ...runnerParent() });
  return "worker01";
}

describe("a process with no harness marker inside a live agent's tree is that agent", () => {
  test("registering it mints no row and answers with the enclosing agent", async () => {
    const directory = claimDir();
    const worker = seedEnclosingWorker(directory);
    const before = liveAgents(directory).length;
    const claim = sessionClaim(machineFromProcess(), directory, undefined, { harness: OPERATOR_HARNESS_ID, sessionToken: undefined, pid: process.pid });
    expect((await registerSession(TEST_HERE, directory, Date.now(), claim, DAEMON_TOKEN)).id).toBe(worker);
    expect(liveAgents(directory)).toHaveLength(before);
    expect(liveAgents(directory).some((row) => row.kind === "operator")).toBe(false);
  }, 30_000);

  test("its identity and kind are the enclosing agent's, never the operator's", () => {
    const directory = claimDir();
    const worker = seedEnclosingWorker(directory);
    expect(selfIdentityOf(TEST_HERE, directory, TERMINAL_CREDENTIAL)?.id).toBe(worker);
    expect(callerKindOf(TEST_HERE, directory, TERMINAL_CREDENTIAL)).toBe("agent");
  });

  test("a plain terminal no row names is a session, never the operator by default", () => {
    const directory = claimDir();
    expect(selfIdentityOf(TEST_HERE, directory, TERMINAL_CREDENTIAL)).toBeNull();
    expect(callerKindOf(TEST_HERE, directory, TERMINAL_CREDENTIAL)).toBe("session");
  });

  test("the store refuses an operator row with a spawner", () => {
    const directory = claimDir();
    const worker = seedEnclosingWorker(directory);
    expect(() => getOrCreateSessionAgent(directory, {
      pid: process.pid, startToken: "start-x", harnessId: OPERATOR_HARNESS_ID, cwd: "/repo", label: "shell",
      host: TEST_HOST, spawnedBy: worker, now: Date.now(),
    })).toThrow(/never filed as the operator/);
  });
});

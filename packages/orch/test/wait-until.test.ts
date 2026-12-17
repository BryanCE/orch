// A held wait on one agent answers once what it waits for is true. Each kind is woken by the change
// that makes it true: a stored result, an attached bridge, or a registered row.
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { attachLink, detachLink, type AgentLink } from "../src/control/agent-links.ts";
import { waitAnywhere, waitHere } from "../src/daemon/server/handlers/wait.ts";
import { acceptResultReport } from "../src/daemon/server/status-report.ts";
import { agentStatusChanged } from "../src/daemon/server/waiters.ts";
import { seedAgent } from "./helpers/agent.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { testServices } from "./helpers/services.ts";
import { removeTempDir, tempOrchDir as mintTempOrchDir } from "./helpers/tempdir.ts";
import { TEST_HERE } from "./helpers/host.ts";

const directories: OrchDir[] = [];
const links: { key: string; link: AgentLink; directory: OrchDir }[] = [];

function tempOrchDir(): OrchDir {
  const directory = mintTempOrchDir("orch-wait-until-");
  directories.push(directory);
  return directory;
}

function recordingLink(): AgentLink {
  return { takes: [], abort: null, reset: null, push: () => undefined, close: () => undefined };
}

afterEach(() => {
  for (const { directory, key, link } of links.splice(0)) detachLink(TEST_HERE, directory, key, link);
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("waitHere until an agent's kind of wait holds", () => {
  test("result resolves true once a result of the agent is stored", async () => {
    const directory = tempOrchDir();
    const state = idleDaemonState(testServices({ orchDir: directory, settings: {} }), directory);
    const key = mintAgentId();
    seedAgent(key, { adapter: "pi" }, directory);
    const waited = waitHere(state, key, { kind: "result" }, 2_000);
    acceptResultReport(directory, key, { text: "done", finishedAt: Date.now(), dispatchId: "dispatch-1" }, Date.now());
    expect((await waited).reached).toBe(true);
  });

  test("registered resolves true for an agent that exists and false in time for one that does not", async () => {
    const directory = tempOrchDir();
    const state = idleDaemonState(testServices({ orchDir: directory, settings: {} }), directory);
    const key = mintAgentId();
    seedAgent(key, { adapter: "pi" }, directory);
    expect((await waitHere(state, key, { kind: "registered" }, 2_000)).reached).toBe(true);
    expect((await waitHere(state, mintAgentId(), { kind: "registered" }, 50)).reached).toBe(false);
  });

  test("registered answers for a caller who holds no lease on the key", async () => {
    const directory = tempOrchDir();
    const state = idleDaemonState(testServices({ orchDir: directory, settings: {} }), directory);
    const key = mintAgentId();
    seedAgent(key, { adapter: "pi" }, directory);
    const caller = { launch: mintAgentId(), session: null, pid: process.pid };
    expect((await waitAnywhere(state, { caller, target: key, until: { kind: "registered" }, timeoutMs: 2_000 })).reached).toBe(true);
  });

  test("up with bridge resolves true after a link attaches and the change is announced", async () => {
    const directory = tempOrchDir();
    const state = idleDaemonState(testServices({ orchDir: directory, settings: {} }), directory);
    const key = mintAgentId();
    seedAgent(key, { adapter: "pi" }, directory);
    const link = recordingLink();
    const waited = waitHere(state, key, { kind: "up", startup: "bridge" }, 2_000);
    attachLink(TEST_HERE, directory, key, link);
    links.push({ directory, key, link });
    agentStatusChanged(key);
    expect((await waited).reached).toBe(true);
  });
});

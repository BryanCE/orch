import { testLaunch } from "./helpers/launch.ts";
import { laneOf } from "../src/store/lane-rows.ts";
import { lane } from "./helpers/lane.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { spawnOneIntoTab } from "../src/daemon/server/spawn/placement.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { registerSpawnedAgent } from "../src/store/spawn-registration.ts";
import { agentView } from "../src/store/agent-view.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { seedOperator, seedOrch } from "./helpers/agent.ts";
import { FakePanedBackend } from "./helpers/backend.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { seedSpace } from "./helpers/space.ts";
import { removeTempDir, tempOrchDir as freshOrchDir } from "./helpers/tempdir.ts";
import { servedServices, type ServedServices } from "./helpers/daemon-state.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { Services } from "../src/types/services.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

/**
 * `registerSpawnedAgent` is the only write.
 *
 * The spawn path called `registerSpawnedAgent` AND `recordSpawned`, and the two
 * had already divided the record between them: registration wrote the harness,
 * plexer, handle and model, while `recordSpawned` supplied the space and the
 * owner's lease. Two writers of one record is the "which record is authoritative"
 * class of bug (1.1, 1.2), and it is only fixed when the second writer is GONE —
 * which means the first must be sufficient on its own.
 */
const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];

// The runner spawns as the operator: a registered parent process and nothing
// else names the owner (Rule 19).
beforeEach(isolateOrchEnv);

function tempOrchDir(): OrchDir {
  const dir = freshOrchDir("orch-one-writer-");
  dirs.push(dir);
  process.env.ORCH_DIR = dir;
  return dir;
}

/** The spawn reads the fleet and writes through orchd: serve the real handler table on this dir. */
function spawningServices(dir: OrchDir): Promise<ServedServices> {
  return servedServices({ orchDir: dir, settings: {} }, servers);
}

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop()!);
  restoreOrchEnv();
});

describe("one writer records a spawned agent (2.1)", () => {
  test("registerSpawnedAgent alone writes the COMPLETE record — space and lease included", () => {
    const dir = tempOrchDir();
    seedSpace(dir, "wsOne");
    const key = mintAgentId();
    const owner = mintAgentId();
    seedOrch(dir, owner);

    registerSpawnedAgent(TEST_HERE, dir, {
      now: Date.now(),
      form: "tui", key, harnessId: "pi", backendId: "herdr", placed: true, handle: "%3",
      cwd: "/tmp", project: null, name: "solo-1", model: "openai/gpt-5.6", space: "wsOne",
      spawner: null, owner, process: { host: TEST_HOST.id, pid: process.pid, startToken: "one-writer-spawned-agent-fixture" },
    });

    const view = agentView(dir, key);
    expect(view?.environment.space).toBe("wsOne");
    expect(view?.environment.plexer).toBe("herdr");
    expect(view?.environment.handle).toBe("%3");
    expect(view?.heldBy?.orchId).toBe(owner);
  });

  test("a spawn leaves NOTHING for a second writer to fill in", async () => {
    const dir = tempOrchDir();
    seedSpace(dir, "wsTwo");
    const owner = seedOperator(dir);

    const agent = await spawnOneIntoTab(await spawningServices(dir), { project: "/fleet/project", form: "tui",
      prepareTerminal: () => Promise.resolve(null), lane: lane("hard"),
      backend: new FakePanedBackend({ id: "herdr" }),
      adapter: piAdapter,
      adapterId: "pi",
      name: "solo-2",
      cwd: "/tmp",
      space: "wsTwo",
      group: "tab1",
      model: "openai/gpt-5.6",
      thinking: "medium",
      launch: testLaunch(),
      spawner: owner, owner,
    });

    const view = agentView(dir, agent.key);
    expect(view?.environment.space).toBe("wsTwo");
    expect(view?.heldBy?.orchId).toBe(owner);
    expect(laneOf(dir, agent.key)).toBe(lane("hard"));
  });

  // A7: a space is optional. Rule 11: NULL means not-applicable, never a sentinel
  // string. 2026-08-29: `placeSpawn` turned "no space" into `""`, registration then
  // demanded a space named "" and every spawn from a human's pane failed with
  // `no space named ""`. The plexer coordinate rides in its OWN field (E10) and
  // is what the pane host receives; orch's space is never handed to the plexer.
  test("a spawn into NO space records no space and hands the plexer only its coordinate", async () => {
    const dir = tempOrchDir();
    seedOperator(dir);
    const backend = new FakePanedBackend({ id: "herdr" });

    const agent = await spawnOneIntoTab(await spawningServices(dir), { project: "/fleet/project", form: "tui",
      prepareTerminal: () => Promise.resolve(null), lane: null,
      backend,
      adapter: piAdapter,
      adapterId: "pi",
      name: "solo-3",
      cwd: "/tmp",
      thinking: "medium",
      space: null,
      workspace: "w7",
      group: "tab1",
      model: "openai/gpt-5.6",
      launch: testLaunch(),
      placement: { split: "right", targetHandle: "fake-pane-0" },
      spawner: null, owner: undefined,
    });

    const view = agentView(dir, agent.key);
    expect(view).toBeDefined();
    expect(view?.environment.space).toBeNull();
    expect(backend.opened.map((request) => request.workspace)).toEqual(["w7"]);
  });

  test("the presence store no longer offers a second way to record an agent", async () => {
    const store: Record<string, unknown> = await import("../src/presence/store.ts");
    expect("recordSpawned" in store).toBe(false);
  });
});

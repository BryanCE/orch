import { testLaunch } from "./helpers/launch.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { spawnOneIntoTab } from "../src/daemon/server/spawn/placement.ts";
import { mintAgentId, isAgentId } from "../src/shared/agent-id.ts";
import { normalizeControlTarget } from "../src/control/normalize-target.ts";
import { spawnedRecords } from "../src/presence/store.ts";
import { agentById, endAgent, ensureHarness } from "../src/store/agent-rows.ts";
import { registerSpawnedAgent } from "../src/store/spawn-registration.ts";
import { setSpace } from "../src/store/interval-rows.ts";
import { agentView } from "../src/store/agent-view.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { errorMessage } from "../src/util.ts";
import { piAdapter } from "../src/adapters/pi.ts";
import { FakePanedBackend } from "./helpers/backend.ts";
import { runnerProcess } from "./helpers/agent.ts";
import { seedStatus } from "./helpers/presence.ts";
import { seedSpace } from "./helpers/space.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { BackendHandle, BackendSpawnOpts } from "../src/types/backend.ts";
import type { AgentAdapter } from "../src/types/adapter.ts";
import { sql } from "drizzle-orm";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { servedServices, type ServedServices } from "./helpers/daemon-state.ts";

import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { Services } from "../src/types/services.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];

beforeEach(() => {
  isolateOrchEnv();
  // These tests drive the spawning orchestrator, not an already spawned worker.
  // Each child identity is minted and passed through the spawn spec itself.
});

function makeTempOrchDir(): OrchDir {
  const dir = tempOrchDir("orch-spawn-identity-");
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

/**
 * A paned environment that records the key it would stamp as launch env
 * (real herdr/tmux put `opts.key` into the launch env verbatim) and returns a
 * pane-native handle distinct from that key.
 *
 * Rule 13: this extends the shared COMPLETE `Backend` fixture rather than
 * casting a two-field object through `unknown`. The cast used to hide that the
 * fake declared none of the pane roles `spawnOneIntoTab` reads.
 */
class KeyRecordingBackend extends FakePanedBackend {
  /** The key the launch was handed, or undefined before the first spawn. */
  envKey: string | undefined;

  constructor(private readonly paneHandle: string) {
    super({ id: "herdr" });
  }

  override spawn(_adapter: AgentAdapter, opts: BackendSpawnOpts): Promise<BackendHandle> {
    this.envKey = opts.key;
    return Promise.resolve(this.paneHandle);
  }
}

function fakePaneBackend(paneHandle: string): { backend: KeyRecordingBackend; envKey: () => string | undefined } {
  const backend = new KeyRecordingBackend(paneHandle);
  return { backend, envKey: () => backend.envKey };
}

describe("one key per pane spawn (12.1)", () => {
  test("identity is an opaque minted id — never the name, never the pane handle", async () => {
    const dir = makeTempOrchDir();
    seedSpace(dir, "wsA");
    const { backend, envKey } = fakePaneBackend("%5");

    const agent = await spawnOneIntoTab(await spawningServices(dir), { project: "/fleet/project", form: "tui",
      prepareTerminal: () => Promise.resolve(null), lane: null,
      backend,
      adapter: piAdapter,
      adapterId: "pi",
      name: "audit-1",
      spawner: null, owner: undefined,
      cwd: "/tmp",
      space: "wsA",
      group: "tab1",
      model: "openai/gpt-5.6",
      thinking: "medium",
      launch: testLaunch(),
    });

    // The key passed via launch env IS the identity key returned to the caller.
    expect(envKey()).toBe(agent.key);

    // A1: identity is the minted id and NOTHING else — no plexer, no space, no
    // handle, and never the human name. Environment is composed separately.
    expect(isAgentId(agent.key)).toBe(true);
    expect(agent.key).not.toBe("audit-1");
    expect(agent.key).not.toBe("%5");

    const view = spawnedRecords(dir).get(agent.key);
    expect(view).toBeDefined();
    // The agent is keyed on the minted id; the plexer, the space and the pane
    // handle are environment axes composed onto it, not parts of its key.
    expect(view!.id).toBe(agent.key);
    expect(view!.environment.space).toBe("wsA");
    expect(view!.environment.plexer).toBe("herdr");
    expect(view!.environment.handle).toBe("%5");
    expect(agentById(dir, agent.key)?.name).toBe("audit-1");
  });

  test("a name freed by a dead agent is reusable, and the two agents differ in identity", async () => {
    const dir = makeTempOrchDir();
    seedSpace(dir, "wsC");
    const services = await spawningServices(dir);
    const spawnAudit = () => spawnOneIntoTab(services, { project: "/fleet/project", form: "tui",
      prepareTerminal: () => Promise.resolve(null), lane: null,
      backend: fakePaneBackend("%9").backend,
      adapter: piAdapter,
      adapterId: "pi",
      name: "audit-1",
      spawner: null, owner: undefined,
      cwd: "/tmp",
      space: "wsC",
      group: "tab1",
      model: "openai/gpt-5.6",
      thinking: "medium",
      launch: testLaunch(),
    });

    // The fake pane reports the runner's own pid, so the first agent is alive
    // until it ENDS; ending frees the name. Under name-as-identity this collided forever.
    const first = await spawnAudit();
    let collision: string | null = null;
    try { await spawnAudit(); } catch (error: unknown) { collision = errorMessage(error); }
    expect(collision).toMatch(/already live/);
    endAgent(dir, first.key, Date.now(), null);
    const second = await spawnAudit();

    expect(second.key).not.toBe(first.key);
    expect(agentById(dir, second.key)?.name).toBe("audit-1");
  });

  test("a spawned agent resolves to exactly one control-target candidate", async () => {
    const dir = makeTempOrchDir();
    seedSpace(dir, "wsB");
    const { backend } = fakePaneBackend("%7");

    const agent = await spawnOneIntoTab(await spawningServices(dir), { project: "/fleet/project", form: "tui",
      prepareTerminal: () => Promise.resolve(null), lane: null,
      backend,
      adapter: piAdapter,
      adapterId: "pi",
      name: "audit-2",
      spawner: null, owner: undefined,
      cwd: "/tmp",
      space: "wsB",
      group: "tab1",
      model: "openai/gpt-5.6",
      thinking: "medium",
      launch: testLaunch(),
    });

    // The agent's bridge stamps its presence under the same key. The join
    // between key and backend handle is the spawn's environment row, never this.
    seedStatus(dir, agent.key, {
      key: agent.key,
      backend: "herdr",
      workspace: "wsB",
      handle: "%7",
      pid: process.pid,
    });

    // Both spellings (the pane id and the key itself) resolve to the one key.
    // A second re-minted identity would make these ambiguous and throw.
    expect(normalizeControlTarget(TEST_HERE, dir, "%7")).toBe(agent.key);
    expect(normalizeControlTarget(TEST_HERE, dir, agent.key)).toBe(agent.key);
  });
});

/** A registry fixture: one harness, and the user-created space a spawn may be
 *  placed into. A7 — a space is user-created and optional, never minted from a
 *  path — so the row exists before any agent can be put in it. */
function registryFixture(space?: string): OrchDir {
  const dir = tempOrchDir("orch-spawn-space-");
  dirs.push(dir);
  ensureHarness(dir, "pi", "pi", 1);
  if (space !== undefined) {
    orm(dir).run(sql`INSERT INTO spaces (id, name, created_by, created_at) VALUES (${space}, ${space}, NULL, ${1})`);
  }
  return dir;
}

function spaceRows(dir: OrchDir, agentId: string): unknown[] {
  return orm(dir).all(sql`SELECT space_id, since, until FROM agent_spaces WHERE agent_id = ${agentId}`);
}

describe("A1: spawn registration records the space as an environment axis", () => {
  test("a spawn into a space writes agent_spaces, and the composer reads it back", () => {
    const dir = registryFixture("wsA");
    const key = mintAgentId();

    registerSpawnedAgent(TEST_HERE, dir, {
      form: "tui", key, harnessId: "pi", backendId: "herdr", placed: true, handle: "%42",
      cwd: "/repo", project: null, name: "worker-1", space: "wsA", model: "openai/gpt-5", spawner: null, process: { ...runnerProcess(), host: TEST_HOST.id },  now: 10,
    });

    // The space is its own open interval, not a column beside the plexer.
    expect(spaceRows(dir, key)).toEqual([{ space_id: "wsA", since: 10, until: null }]);
    // And it comes back through the ONE composed read, beside the plexer it is
    // independent of. Nothing parses either of them out of `key`.
    expect(agentView(dir, key)?.environment).toEqual({
      plexer: "herdr", handle: "%42", space: "wsA", worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: TEST_HOST, cwd: "/repo",
    });
  });

  test("a spawn stating no space records NO ROW — a missing axis is a missing row", () => {
    const dir = registryFixture();
    const key = mintAgentId();

    registerSpawnedAgent(TEST_HERE, dir, {
      // States no plexer and no space: a capless agent is in no plexer, and that
      // is an ANSWER, not a gap for a second writer to close.
      form: "oneshot", key, harnessId: "pi", placed: false,
      cwd: "/repo", project: null, name: "detached-1", model: "openai/gpt-5", spawner: null, process: { ...runnerProcess(), host: TEST_HOST.id },  now: 10,
    });

    // Not a NULL column, not the invented place called "local": no row at all.
    expect(spaceRows(dir, key)).toEqual([]);
    expect(agentView(dir, key)?.environment).toEqual({
      plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: TEST_HOST, cwd: "/repo",
    });
  });

  test("moving an agent to another space closes the old interval and keeps its identity", () => {
    const dir = registryFixture("wsA");
    orm(dir).run(sql`INSERT INTO spaces (id, name, created_by, created_at) VALUES ('wsB', 'wsB', NULL, 1)`);
    const key = mintAgentId();

    registerSpawnedAgent(TEST_HERE, dir, {
      form: "tui", key, harnessId: "pi", backendId: "herdr", placed: true, handle: "%42",
      cwd: "/repo", project: null, name: "worker-1", space: "wsA", model: "openai/gpt-5", spawner: null, process: { ...runnerProcess(), host: TEST_HOST.id },  now: 10,
    });
    setSpace(dir, key, 20, "wsB");

    // The whole point of splitting the axis out of the key: the agent MOVED and
    // is still the same agent, with the move recorded as history.
    expect(spaceRows(dir, key)).toEqual([
      { space_id: "wsA", since: 10, until: 20 },
      { space_id: "wsB", since: 20, until: null },
    ]);
    expect(agentView(dir, key)?.id).toBe(key);
    expect(agentView(dir, key)?.environment.space).toBe("wsB");
  });
});

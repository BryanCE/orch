import { placeHere } from "../src/process-place.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { buildEntities } from "../src/entities/inventory.ts";
import { PRESENCE_SCHEMA } from "../src/presence/schema.ts";
import { orm } from "../src/store/connection.ts";
import { ensureHarness, ensurePlexer, insertAgent } from "../src/store/agent-rows.ts";
import { setHandle } from "../src/store/interval-rows.ts";
import { FakePanedBackend, fakePane, withRegisteredBackendAsync } from "./helpers/backend.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { testServices } from "./helpers/services.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { seedLiveProcess } from "./helpers/agent.ts";
import { sql } from "drizzle-orm";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

/**
 * Orch confidently vouched for panes the plexer no longer had.
 *
 * Four agents listed with a pane id and `alive=True` while herdr answered
 * `pane_not_found` for every one of them. `orch dispatch` accepted the target
 * and then reported an unexplained non-acknowledgement; `orch peek` crashed with
 * a raw herdr error and a stack trace.
 *
 * **A row is not evidence that a pane exists.** The ENVIRONMENT says whether a
 * pane is there, and the plexer's inventory is that
 * answer. A recorded handle the plexer does not list is a handle orch no longer
 * has, and orch must say so rather than hand it to a pane operation.
 *
 * The agent itself is NOT gone (Rule 11: a pane is an optimisation, work
 * survives losing one). It is an agent with no shortcut — reachable through its
 * link, and answered with an absence by anything that needs a screen (E14).
 */

const dirs: OrchDir[] = [];
const oldDir = process.env.ORCH_DIR;

afterEach(() => {
  if (oldDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = oldDir;
  while (dirs.length) removeTempDir(dirs.pop()!);
});

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-row-not-pane-");
  dirs.push(dir);
  process.env.ORCH_DIR = dir;
  // Only an enabled plexer is asked for its inventory; the fake registers as headless.
  writeSettingsFixture(dir, {
    enabled: { adapters: ["pi"], backends: ["headless"] },
    defaults: { adapter: "pi", backend: "headless" },
  });
  orm(dir);
  return dir;
}

/** An agent orch spawned into a plexer pane, recorded exactly as spawn records it. */
function seedAgentInPane(dir: OrchDir, id: string, handle: string): void {
  ensureHarness(dir, "pi", "pi", 1);
  ensurePlexer(dir, "headless", "headless");
  insertAgent(dir, { host: TEST_HOST, id, harnessId: "pi", cwd: "/work", name: id, createdAt: 1 });
  orm(dir).run(sql`INSERT INTO agent_plexers (agent_id, plexer_id) VALUES (${id}, ${"headless"})`);
  setHandle(dir, placeHere(TEST_HERE, dir, id), 10, handle);
}

/** A live agent: its recorded process is this runner, so the failure cannot be blamed on a dead process. */
function seedLivePresence(dir: OrchDir, id: string): void {
  seedLiveProcess(dir, id);
  const directory = join(dir, "agents", id);
  mkdirSync(directory, { recursive: true });
  writeFileSync(join(directory, "status.json"), JSON.stringify({
    schema: PRESENCE_SCHEMA, key: id, agent: "pi", state: "idle",
  }));
}

async function entityFor(id: string, panes: readonly ReturnType<typeof fakePane>[]) {
  const backend = new FakePanedBackend({ id: "headless", panes });
  const entities = await withRegisteredBackendAsync(backend, () => buildEntities(TEST_HERE, orchDirAt(process.env.ORCH_DIR!), testServices({ orchDir: orchDirAt(process.env.ORCH_DIR!), settings: { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } } }).settings.current()));
  return entities.find((entity) => entity.key === id);
}

describe("a row is not evidence that a pane exists (U1, U4)", () => {
  test("a recorded handle the plexer does not list is reported as NO pane", async () => {
    const dir = fixture();
    seedAgentInPane(dir, "goneagent1", "w7:p2B");
    seedLivePresence(dir, "goneagent1");

    // The plexer is asked and lists a different pane entirely: the recorded one
    // is gone. This is the exact herdr `pane_not_found` case.
    const entity = await entityFor("goneagent1", [fakePane("w7:p9Z")]);

    expect(entity?.paneId).toBeNull();
  });

  test("the agent itself is still there — losing a pane costs a shortcut, not a life", async () => {
    const dir = fixture();
    seedAgentInPane(dir, "goneagent1", "w7:p2B");
    seedLivePresence(dir, "goneagent1");

    const entity = await entityFor("goneagent1", [fakePane("w7:p9Z")]);

    // Rule 11: a pane is an optimisation and work survives losing one. The agent
    // is still orch's, still listed, still addressable through its link.
    expect(entity).toBeDefined();
    expect(entity?.managed).toBe(true);
    expect(entity?.presence?.liveness === "alive").toBe(true);
  });

  test("a handle the plexer DOES list is kept", async () => {
    const dir = fixture();
    seedAgentInPane(dir, "liveagent1", "w7:p2B");
    seedLivePresence(dir, "liveagent1");

    const entity = await entityFor("liveagent1", [fakePane("w7:p2B")]);

    expect(entity?.paneId).toBe("w7:p2B");
  });
});

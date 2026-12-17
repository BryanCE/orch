import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { applyFixes } from "../src/daemon/server/doctor/runner.ts";
import { checkSpawnLimits } from "../src/daemon/server/doctor/settings-file.ts";
import { assertHostCapacity, assertSpaceCapacity, assertSpawnCapacity, spawnPolicyError } from "../src/daemon/server/spawn/admission.ts";
import { liveSpawnCounts } from "../src/policy/capacity.ts";
import { SpawnRefusalError } from "../src/refusal.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { seedStatus, statusRow } from "./helpers/presence.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { agentViewFixture } from "./helpers/views.ts";
import { testHost } from "./helpers/host.ts";
import type { AgentView } from "../src/protocol/shapes/fleet.ts";
import type { PresenceEntry } from "../src/protocol/shapes/fleet.ts";

import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
const dirs: OrchDir[] = [];
const oldOrchDir = process.env.ORCH_DIR;
let storeUnderTest: OrchDir | undefined;

/** `records()` seeds real status files, and where they land is whatever ORCH_DIR says.
 *  Every test gets its own store before it runs, so a test that never names one cannot
 *  write its fixtures into the live ~/.orch. */
beforeEach(() => {
  storeUnderTest = tempOrchDir("orch-spawn-limits-");
  dirs.push(storeUnderTest);
  process.env.ORCH_DIR = storeUnderTest;
});

function storeDir(): OrchDir {
  if (storeUnderTest === undefined) throw new Error("store not initialized");
  return storeUnderTest;
}

/** Liveness is `alive`, which the loader fills from the recorded process row —
 *  presence carries state, never a pid a fixture can pass off as one. */
function presence(key: string, alive = true): PresenceEntry {
  seedStatus(storeDir(), key, { key });
  return { key, status: statusRow({ agentId: key }), result: null, liveness: alive ? "alive" : "dead" };
}

/** Both maps are keyed by the MINTED ID; presence joins to an agent by identity,
 *  never by the pane-bearing key. */
function records(entries: [string, string, string?][]): { views: Map<string, AgentView>; presence: Map<string, PresenceEntry> } {
  const views = new Map<string, AgentView>();
  const live = new Map<string, PresenceEntry>();
  for (const [id, space, spawnedBy] of entries) {
    views.set(id, agentViewFixture(id, {
      spawnedBy: spawnedBy ?? null,
      spawnedByName: spawnedBy ?? null,
      rootAgentId: spawnedBy ?? id,
      environment: { space },
    }));
    live.set(id, presence(id));
  }
  return { views, presence: live };
}

afterEach(() => {
  while (dirs.length) removeTempDir(dirs.pop()!);
  if (oldOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = oldOrchDir;
});

function capacityRefusal(
  settings: Parameters<typeof assertSpawnCapacity>[1],
  workspace: string,
  requested: number,
  data: { views: Map<string, AgentView>; presence: Map<string, PresenceEntry> },
): string {
  // A refusal THROWS and prints nothing: `die()` belongs to the CLI boundary,
  // never inside a function another command calls (bug 1.11). The message the
  // caller would print is the error's own.
  try {
    assertSpawnCapacity(TEST_HERE, settings, workspace, requested, data.views, data.presence);
  } catch (error: unknown) {
    if (error instanceof SpawnRefusalError) return error.message;
    throw error;
  }
  throw new Error("expected spawn capacity refusal");
}

describe("spawn limits", () => {
  test("schema loads global and workspace caps", () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 12, max_agents_per_space: { wD: 4 } } });
    expect(fileSettingsManager(dir, Date.now).current().fleet).toEqual({ max_agents_total: 12, max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, max_agents_per_space: { wD: 4 }, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false });
  });

  test.each([0, -1, 1.5])("rejects invalid cap %s with file and key", (value) => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: value } });
    expect(() => fileSettingsManager(dir, Date.now).current()).toThrow(/settings\.json/);
    expect(() => fileSettingsManager(dir, Date.now).current()).toThrow(/fleet\.max_agents_total/);
  });

  test("omitted fleet caps normalize to defaults", () => {
    const dir = storeDir();
    writeSettingsFixture(dir);
    expect(fileSettingsManager(dir, Date.now).current().fleet).toEqual({ max_agents_total: undefined, max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, max_agents_per_space: {}, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false });
  });

  test("global boundary refusal data counts the whole request", () => {
    const dir = storeDir();
    const data = records([["a", "wA"], ["b", "wB"], ["c", "wB"], ["d", "wC"], ["e", "wC"]]);
    expect([...liveSpawnCounts(data.views, data.presence).entries()]).toEqual([["wA", 1], ["wB", 2], ["wC", 2]]);
    writeSettingsFixture(dir, { fleet: { max_agents_total: 6 } });
    const settings = fileSettingsManager(dir, Date.now).current();
    expect(settings.fleet.max_agents_total).toBe(6);
    expect(capacityRefusal(settings, "wA", 2, data)).toBe(`spawn refused: would put host ${TEST_HOST.name} at 7/6 agents (5 live + 2 requested; fleet.max_agents_total)`);
  });

  test("one workspace may use the full global allotment", () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 6 } });
    const settings = fileSettingsManager(dir, Date.now).current();
    const data = records([["a", "wD"], ["b", "wD"], ["c", "wD"]]);
    expect(liveSpawnCounts(data.views, data.presence).get("wD")).toBe(3);
    expect(() => assertSpawnCapacity(TEST_HERE, settings, "wD", 3, data.views, data.presence)).not.toThrow();
  });

  test("workspace cap is independent of global headroom", () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 12, max_agents_per_space: { wD: 4 } } });
    const settings = fileSettingsManager(dir, Date.now).current();
    const data = records([["a", "wD"], ["b", "wD"], ["c", "wD"]]);
    expect(capacityRefusal(settings, "wD", 2, data)).toBe("spawn refused: would put wD at 5/4 agents (3 live + 2 requested; fleet.max_agents_per_space.wD)");
  });

  test("uncapped space is bounded only by global count", () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 6 } });
    const settings = fileSettingsManager(dir, Date.now).current();
    const data = records([["a", "wD"], ["b", "wX"]]);
    expect(() => assertSpawnCapacity(TEST_HERE, settings, "wX", 4, data.views, data.presence)).not.toThrow();
    expect(capacityRefusal(settings, "wX", 5, data)).toBe(`spawn refused: would put host ${TEST_HOST.name} at 7/6 agents (2 live + 5 requested; fleet.max_agents_total)`);
  });

  test("the total is this host's: agents the fleet runs on another host leave its headroom whole", () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 3 } });
    const settings = fileSettingsManager(dir, Date.now).current();
    const data = records([["a", "wD"], ["b", "wD"], ["far-1", "wD"], ["far-2", "wD"]]);
    const far = testHost("far-id", "far");
    for (const id of ["far-1", "far-2"]) data.views.set(id, agentViewFixture(id, { environment: { space: "wD", host: far } }));
    expect(() => assertHostCapacity(TEST_HERE, settings, 1, data.views, data.presence)).not.toThrow();
    expect(capacityRefusal(settings, "wD", 2, data)).toBe(`spawn refused: would put host ${TEST_HOST.name} at 4/3 agents (2 live + 2 requested; fleet.max_agents_total)`);
  });

  test("a space cap counts the space's agents on every host", () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_per_space: { wD: 2 } } });
    const settings = fileSettingsManager(dir, Date.now).current();
    const data = records([["a", "wD"], ["far-1", "wD"]]);
    data.views.set("far-1", agentViewFixture("far-1", { environment: { space: "wD", host: testHost("far-id", "far") } }));
    expect(() => assertSpaceCapacity(settings, "wD", 1, data.views, data.presence)).toThrow("spawn refused: would put wD at 3/2 agents (2 live + 1 requested; fleet.max_agents_per_space.wD)");
  });

  test("foreign pack members do not consume the caller's pack cap", () => {
    const data = records([
      ["root-child-1", "wD", "root"], ["root-child-2", "wD", "root"],
      ["root-child-3", "wD", "root"], ["root-child-4", "wD", "root"],
      ["root-child-5", "wD", "root"], ["root-child-6", "wD", "root"],
      ["root-child-7", "wD", "root"], ["root-child-8", "wD", "root"],
      ["foreign-1", "wD", "other-root"], ["foreign-2", "wD", "other-root"],
    ]);
    expect(spawnPolicyError(TEST_HERE, { fleet: { max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, max_agents_per_space: {}, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false } }, "wD", 1, data.views, data.presence, "root")).toBeNull();
  });

  test("an agent whose recorded process is gone frees capacity", () => {
    const data = records([["dead", "wD"], ["live", "wD"]]);
    data.presence.set("dead", presence("dead", false));
    expect(liveSpawnCounts(data.views, data.presence)).toEqual(new Map([["wD", 1]]));
  });

  test("foreign panes never count", () => {
    const data = records([["orch", "wD"]]);
    data.presence.set("foreign", presence("foreignag1"));
    expect(liveSpawnCounts(data.views, data.presence).get("wD")).toBe(1);
  });

  test("doctor reports an unsatisfiable workspace cap without a fix", async () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 4, max_agents_per_space: { wX: 8 } } });
    const result = await checkSpawnLimits(fileSettingsManager(dir, Date.now).current());
    expect(result.status).toBe("warn");
    expect(result.fix).toBeUndefined();
    expect(result.detail).toContain("fleet.max_agents_per_space.wX");
    expect(result.detail).toContain("fleet.max_agents_total");
    expect(applyFixes([result])).toEqual({ applied: [] });
  });

  test("doctor accepts satisfiable limits", async () => {
    const dir = storeDir();
    writeSettingsFixture(dir, { fleet: { max_agents_total: 8, max_agents_per_space: { wX: 4 } } });
    expect(await checkSpawnLimits(fileSettingsManager(dir, Date.now).current())).toMatchObject({ status: "ok" });
  });
});

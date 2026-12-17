import { afterEach, describe, expect, test } from "bun:test";
import { fleetNames, statusRowFromEntity } from "../src/daemon/server/fleet-rows.ts";
import { ownerLabel } from "../src/commands/status/table.ts";
import { deriveDriveState, fleetLeaseFacts } from "../src/agent/drive-state.ts";
import { agentViewIndex } from "../src/store/agent-view.ts";
import { ensureHarness, insertAgent } from "../src/store/agent-rows.ts";
import { acquireLease } from "../src/store/lease-rows.ts";
import { seedLiveProcess } from "./helpers/agent.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { presenceEntryFixture, statusRow } from "./helpers/presence.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { Entity } from "../src/protocol/shapes/fleet.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

const dirs: OrchDir[] = [];
afterEach(() => {
  while (dirs.length > 0) removeTempDir(dirs.pop()!);
});

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-status-unleased-");
  dirs.push(dir);
  ensureHarness(dir, "pi", "Pi", 1);
  insertAgent(dir, { host: TEST_HOST, id: WORKER_ID, harnessId: "pi", cwd: "/tmp", name: "worker", createdAt: 1 });
  insertAgent(dir, { host: TEST_HOST, id: "live", harnessId: "pi", cwd: "/tmp", name: "live", createdAt: 1 });
  insertAgent(dir, { host: TEST_HOST, id: "dead", harnessId: "pi", cwd: "/tmp", name: "dead", createdAt: 1 });
  seedLiveProcess(dir, "live", 1);
  return dir;
}

/** A1: the worker's key IS its minted id. The old fixture spelled it
 *  `headless~local~worker`, which welded a plexer and an invented place called
 *  "local" into the one fact that may never change. */
const WORKER_ID = "worker0001";

function entity(): Entity {
  const key = WORKER_ID;
  return {
    key, paneId: null, managed: true, name: "worker", tabLabel: null, agent: "pi", focused: false,
    // A detached agent is in no plexer and no space: that is a missing row, not
    // a place named "local".
    backendStatus: null, backend: null, presence: presenceEntryFixture({ key, status: statusRow({ agentId: key, state: "idle" }) }),
    sessionPath: null, presenceOnly: false, ended: false, space: null, host: TEST_HOST,
  };
}

/** The row as `buildFleetStatus` composes it: the lease is read off the composed fleet, never a second store read. */
function composed(dir: OrchDir): { row: ReturnType<typeof statusRowFromEntity>; label: string | null } {
  const views = agentViewIndex(dir);
  const row = statusRowFromEntity(entity(), views, fleetLeaseFacts(TEST_HERE, dir, views), () => undefined, () => undefined, () => null, dir, null, (name) => process.env[name]);
  return { row, label: ownerLabel(row, fleetNames([row], views, {})) };
}

describe("status owner rendering", () => {
  test("leased by a live holder shows that holder", () => {
    const dir = fixture();
    acquireLease(dir, WORKER_ID, "live", 2);
    const drive = deriveDriveState(TEST_HERE, entity().key, { directory: dir, currentOrchId: "caller" });
    const { row, label } = composed(dir);
    expect(drive.owner).toBe("live");
    expect(row.lease).toEqual({ holderId: "live", holderAlive: true });
    expect(label).toBe("live");
  });

  test("a dead holder is shown as unleased with the holder gone", () => {
    const dir = fixture();
    acquireLease(dir, WORKER_ID, "dead", 2);
    const drive = deriveDriveState(TEST_HERE, entity().key, { directory: dir, currentOrchId: "caller" });
    const { row, label } = composed(dir);
    expect(drive.owner).toBe("no orch driving it (holder gone)");
    expect(row.lease).toEqual({ holderId: "dead", holderAlive: false });
    expect(label).toBe("no orch driving it (holder gone)");
  });

  test("an agent never leased shows no orch driving it", () => {
    const dir = fixture();
    const drive = deriveDriveState(TEST_HERE, entity().key, { directory: dir, currentOrchId: "caller" });
    const { row, label } = composed(dir);
    expect(drive.owner).toBe("no orch driving it");
    expect(row.lease).toBeNull();
    expect(row.leaseKnown).toBe(true);
    expect(label).toBe("no orch driving it");
  });
});

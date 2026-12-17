import { testHost } from "./helpers/host.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { renderStatusTable } from "../src/commands/status/table.ts";
import { statusRowFromEntity } from "../src/daemon/server/fleet-rows.ts";
import { buildFleetStatus } from "../src/daemon/server/fleet-status.ts";
import { fleetLeaseFacts } from "../src/agent/drive-state.ts";
import { seedStatus, statusRow as presenceStatusRow } from "./helpers/presence.ts";
import { fleetFixture, statusRowFixture } from "./helpers/status-row.ts";
import type { StatusRow } from "../src/protocol/shapes/fleet.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { Entity } from "../src/protocol/shapes/fleet.ts";
import { testServices } from "./helpers/services.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
function row(overrides: Partial<StatusRow> = {}): StatusRow {
  return statusRowFixture({
    key: "agent00001", agentId: "agent00001", paneId: "pane-1", name: "worker", tab: "tab", agent: "pi",
    model: "pi/model", state: "working", task: "Q: approve", lastText: "finished", ...overrides,
  });
}

const oldOrchDir = process.env.ORCH_DIR;
const tempDirs: OrchDir[] = [];

afterEach(() => {
  if (oldOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = oldOrchDir;
  while (tempDirs.length > 0) removeTempDir(tempDirs.pop()!);
});

function entityWithQuestion(): Entity {
  return {
    key: "agent00001", paneId: null, managed: true, name: "worker", tabLabel: null,
    agent: "pi", focused: false, backendStatus: null, backend: null, sessionPath: null,
    presenceOnly: true, ended: false, space: null, host: TEST_HOST,
    presence: {
      key: "agent00001", liveness: "alive", result: " finished  ",
      status: presenceStatusRow({ agentId: "agent00001", state: "asking", task: "Q: approve" }),
    },
  };
}

describe("status rendering has one row shape and one table renderer", () => {
  test("task and last text use the same spelling in the row and table cell", () => {
    const directory = tempOrchDir("orch-status-row-shape-");
    tempDirs.push(directory);
    const statusRow = statusRowFromEntity(entityWithQuestion(), new Map(), fleetLeaseFacts(TEST_HERE, directory, new Map()), () => undefined, () => undefined, () => null, directory, null, (name) => process.env[name]);
    const table = renderStatusTable(fleetFixture([statusRow]), { showSpace: false, showOwner: false, showBranch: false }, { host: false, columns: new Set() }, 0);
    expect(statusRow.task).toBe("Q: approve");
    expect(table).toContain("Q: approve");
    expect(statusRow.lastText).toBe("finished");
    expect(table).toContain("finished");
  });

  test("local and remote rows share the renderer; remote adds only HOST", () => {
    const local = row({ host: testHost("local") });
    const remote = row({ host: testHost("remote") });
    const flags = { showSpace: false, showOwner: false, showBranch: false };
    const localTable = renderStatusTable(fleetFixture([local]), flags, { host: false, columns: new Set() }, 0);
    const remoteTable = renderStatusTable(fleetFixture([remote]), flags, { host: true, columns: new Set() }, 0);
    expect(localTable.split("\n")[0]).not.toContain("HOST");
    expect(remoteTable.split("\n")[0]?.startsWith("HOST")).toBe(true);
    expect(remoteTable).toContain("remote");
  });

  test("the fleet builds one row per presence record and needs no caller to do it", async () => {
    const root = tempOrchDir("orch-status-rows-");
    tempDirs.push(root);
    process.env.ORCH_DIR = root;
    for (const key of ["fleet00001", "fleet00002", "fleet00003"]) {
      seedStatus(root, key, { agent: "pi", state: "idle" });
    }
    const settings = testServices({ orchDir: root, settings: {} }).settings.current();
    const fleet = await buildFleetStatus(TEST_HERE, settings, { directory: root, caller: null }, (name) => process.env[name]);
    expect(fleet.rows).toHaveLength(3);
    expect(fleet.names).toEqual({
      agents: { fleet00001: "fleet00001", fleet00002: "fleet00002", fleet00003: "fleet00003" },
      spaces: {},
    });
  });
});

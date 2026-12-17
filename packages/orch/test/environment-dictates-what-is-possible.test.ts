import { ensureHost, ensureHostPlexer, hostPlexers } from "../src/store/host-rows.ts";
import { placeHere } from "../src/process-place.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { orm } from "../src/store/connection.ts";
import { agentView } from "../src/store/agent-view.ts";
import { ensureHarness, ensurePlexer, insertAgent } from "../src/store/agent-rows.ts";
import { setHandle, setSpace } from "../src/store/interval-rows.ts";
import { seedSpace } from "./helpers/space.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { isRecord } from "../src/util.ts";
import { sql } from "drizzle-orm";

import { row } from "./helpers/rows.ts";
import type { OrchDir } from "../src/types/core.ts";
import { testHost } from "./helpers/host.ts";
import { hostIdFrom } from "../src/host.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
/**
 * What is possible changes when WHAT IS THERE changes: a move (a new environment
 * record) or an upgrade (a new `host_plexers` row).
 * Neither is a negotiation at the moment of acting.
 *
 * E13 already proved orch never probes for a method. This row is the other half:
 * the thing that DOES change what an agent can do is a recorded fact about where
 * it is, written when it moves — not asked for when orch goes to act, and never
 * stored as a capability of its own. A capability row would be a third place the
 * truth lives, and the one that goes stale.
 */

const dirs: OrchDir[] = [];
afterEach(() => { while (dirs.length) removeTempDir(dirs.pop()!); });

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-possible-");
  dirs.push(dir);
  orm(dir);
  return dir;
}

function seedAgent(dir: OrchDir, id: string): string {
  ensureHarness(dir, "pi", "pi", 1);
  insertAgent(dir, { host: TEST_HOST, id, harnessId: "pi", cwd: "/work", name: id, createdAt: 1 });
  return id;
}

function openIntervals(dir: OrchDir, table: string, agentId: string): number {
  const found = row(orm(dir), sql`SELECT COUNT(*) AS n FROM ${sql.raw(table)} WHERE agent_id = ${agentId} AND until IS NULL`);
  return isRecord(found) && typeof found.n === "number" ? found.n : -1;
}

describe("the environment dictates what is possible, and nothing negotiates it (E15)", () => {
  test("a MOVE is a new environment record, and what is possible follows it at once", () => {
    const dir = fixture();
    const agent = seedAgent(dir, "moveagent1");

    // No handle: this agent has no pane. That absence is the answer orch gives
    // to `orch zoom` (E14) - it is not a capability orch looked up anywhere.
    expect(agentView(dir, agent)?.environment.handle).toBeNull();

    setHandle(dir, placeHere(TEST_HERE, dir, agent), 10, "w1:p1");
    expect(agentView(dir, agent)?.environment.handle).toBe("w1:p1");

    // The move is the record. Nothing was asked of the plexer, and nothing was
    // written about what the agent may now do.
    setHandle(dir, placeHere(TEST_HERE, dir, agent), 20, "w2:p7");
    expect(agentView(dir, agent)?.environment.handle).toBe("w2:p7");
    expect(openIntervals(dir, "agent_handles", agent)).toBe(1);
  });

  test("a move closes the interval it left, so history says WHERE it was and WHEN", () => {
    const dir = fixture();
    const agent = seedAgent(dir, "moveagent2");
    setHandle(dir, placeHere(TEST_HERE, dir, agent), 10, "w1:p1");
    setHandle(dir, placeHere(TEST_HERE, dir, agent), 20, "w2:p7");

    const rows = orm(dir)
      .all(sql`SELECT handle, since, until FROM agent_handles WHERE agent_id = ${agent} ORDER BY since`)
      .flatMap((value): { handle: string; since: number; until: number | null }[] => {
        if (!isRecord(value) || typeof value.handle !== "string" || typeof value.since !== "number") return [];
        return [{ handle: value.handle, since: value.since, until: typeof value.until === "number" ? value.until : null }];
      });

    expect(rows).toEqual([
      { handle: "w1:p1", since: 10, until: 20 },
      { handle: "w2:p7", since: 20, until: null },
    ]);
  });

  test("moving one axis leaves every other axis exactly where it was", () => {
    const dir = fixture();
    const agent = seedAgent(dir, "moveagent3");
    seedSpace(dir, "space00001");
    setSpace(dir, agent, 5, "space00001");
    setHandle(dir, placeHere(TEST_HERE, dir, agent), 10, "w1:p1");

    setHandle(dir, placeHere(TEST_HERE, dir, agent), 20, "w2:p7");

    // A14/A15: the axes are independent satellites, so a move is a move - never
    // a rewrite of the agent that would take its other facts with it.
    const environment = agentView(dir, agent)?.environment;
    expect(environment?.handle).toBe("w2:p7");
    expect(environment?.space).toBe("space00001");
  });

  test("an UPGRADE is a NEW host_plexers row, not an overwrite of the old one", () => {
    const dir = fixture();
    ensureHost(dir, testHost("host0001", "host0001", "linux"), 1);
    ensurePlexer(dir, "herdr", "herdr");
    ensureHostPlexer(dir, hostIdFrom("host0001"), "herdr", "0.9.0", 10);

    ensureHostPlexer(dir, hostIdFrom("host0001"), "herdr", "1.0.0", 20);

    const rows = hostPlexers(dir, hostIdFrom("host0001"), "herdr");
    expect(rows).toEqual([
      { hostId: hostIdFrom("host0001"), plexerId: "herdr", since: 10, until: 20, version: "0.9.0" },
      { hostId: hostIdFrom("host0001"), plexerId: "herdr", since: 20, until: null, version: "1.0.0" },
    ]);
  });

  test("re-declaring the SAME version is not an upgrade and opens no second row", () => {
    const dir = fixture();
    ensureHost(dir, testHost("host0002", "host0002", "linux"), 1);
    ensurePlexer(dir, "herdr", "herdr");
    ensureHostPlexer(dir, hostIdFrom("host0002"), "herdr", "1.0.0", 10);

    ensureHostPlexer(dir, hostIdFrom("host0002"), "herdr", "1.0.0", 20);

    // `one_install` admits exactly one open row. A hello that re-states what is
    // already true must not churn the interval, or every registration would read
    // as a fresh install.
    expect(hostPlexers(dir, hostIdFrom("host0002"), "herdr")).toEqual([
      { hostId: hostIdFrom("host0002"), plexerId: "herdr", since: 10, until: null, version: "1.0.0" },
    ]);
  });

  test("nothing anywhere records what an agent CAN do", () => {
    const dir = fixture();
    const names = orm(dir)
      .all(sql`SELECT name FROM sqlite_master WHERE type = 'table'`)
      .flatMap((value): string[] => (isRecord(value) && typeof value.name === "string" ? [value.name] : []));

    // E13: no capability rows, nothing declared to orch by a plexer, nothing
    // negotiated. What is possible is READ from where the thing is, every time.
    for (const table of names) {
      expect(table).not.toMatch(/capabilit|negotiat|supports|feature/i);
    }
  });
});

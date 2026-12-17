import { ensureHost } from "../src/store/host-rows.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { ensureHarness, getOrCreateSessionAgent, insertAgent, packMembers } from "../src/store/agent-rows.ts";
import { acquireLease, adoptLease, currentLease, leaseHistory, leasesByOrch, openLeaseId, releaseLease } from "../src/store/lease-rows.ts";
import { holderOf } from "../src/store/agent-view.ts";
import { orm } from "../src/store/connection.ts";
import { leasePayloadFrom } from "../src/daemon/server/fleet-rows.ts";
import { storeLeaseFacts } from "../src/agent/drive-state.ts";
import { dispatch, governWrite, message } from "../src/daemon/server/handlers/write.ts";
import { presenceAgentDir } from "../src/presence/history.ts";
import { processStartToken } from "../src/process-identity.ts";
import { adoptAgent, detachAgent, renameTarget, resolveTarget } from "../src/daemon/server/handlers/lease.ts";
import { resolveSpawnNames } from "../src/commands/spawn/names.ts";
import { parseCommand } from "../src/commands/registry.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { sql } from "drizzle-orm";
import { testServices } from "./helpers/services.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import type { OrchDir } from "../src/types/core.ts";

import { row } from "./helpers/rows.ts";
import { setAgentKind } from "./helpers/agent.ts";
import { recordProcess } from "../src/store/interval-rows.ts";
import { placeHere } from "../src/process-place.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
const dirs: OrchDir[] = [];
const oldOrchDir = process.env.ORCH_DIR;
afterEach(() => {
  while (dirs.length) removeTempDir(dirs.pop()!);
  if (oldOrchDir === undefined) delete process.env.ORCH_DIR; else process.env.ORCH_DIR = oldOrchDir;
});

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-lease-authority-");
  dirs.push(dir);
  ensureHarness(dir, "pi", "pi", 1);
  ensureHost(dir, TEST_HOST, 1);
  return dir;
}

function agent(dir: OrchDir, id: string, name = id, spawnedBy: string | null = null): void {
  insertAgent(dir, { host: TEST_HOST, id, name, spawnedBy, harnessId: "pi", cwd: dir, createdAt: 1 });
}

/** An agent whose recorded process instance is this test process: provably alive. */
function live(dir: OrchDir, id: string, name = id): void {
  agent(dir, id, name);
  const token = processStartToken(process.pid);
  if (!token) throw new Error("test process has no start token");
  recordProcess(dir, placeHere(TEST_HERE, dir, id), 1, { pid: process.pid, startToken: token });
}

/** An agent with a recorded process that is provably NOT this process instance. */
function daemonState(directory: OrchDir) {
  return idleDaemonState(testServices({ orchDir: directory, settings: null }), directory);
}

function dead(dir: OrchDir, id: string, name = id): void {
  agent(dir, id, name);
  recordProcess(dir, placeHere(TEST_HERE, dir, id), 1, { pid: process.pid, startToken: "not-this-process-instance" });
}

// C3 - An orch can never touch another orch's agents: not their panes, not their
// model, nothing. The gate is mutual exclusion against a LIVE holder only.
describe("C3 foreign agents are untouchable", () => {
  test("every driving verb is refused while a live foreign orch holds the lease", async () => {
    const dir = fixture();
    live(dir, "orch-a");
    agent(dir, "caller-orch");
    agent(dir, "worker", "worker", "orch-a");
    setAgentKind(dir, "orch-a", "session");
    acquireLease(dir, "worker", "orch-a", 2);
    // dispatch / message / model / reset all reach the same daemon gate.
    const state = daemonState(dir);
    const dispatchRefusal = await dispatch(state, { target: "worker", text: "hello", actor: "caller-orch" })
      .then(() => null, (error: unknown) => error);
    const messageRefusal = await message(state, { target: "worker", text: "hello", actor: "caller-orch" })
      .then(() => null, (error: unknown) => error);
    expect(dispatchRefusal).toBeInstanceOf(Error);
    expect(messageRefusal).toBeInstanceOf(Error);
    if (!(dispatchRefusal instanceof Error) || !(messageRefusal instanceof Error)) throw new Error("expected drive refusals");
    expect(messageRefusal.message).toBe(dispatchRefusal.message);
    expect(dispatchRefusal.message).toContain("orch-a");
    // The message up is delivered, and delivery reads the settings.
    const up = await message(idleDaemonState(testServices({ orchDir: dir }), dir), { target: "orch-a", text: "hello back", actor: "worker" });
    expect(up).toMatchObject({ accepted: true, answered: false });
    // The lease commands answer with the same rule, without a daemon.
    expect(() => detachAgent(TEST_HERE, dir, "worker", "caller-orch")).toThrow(/leased by live orch orch-a/);
    expect(() => adoptAgent(TEST_HERE, dir, "worker", "caller-orch")).toThrow(/leased by live orch orch-a/);
    expect(() => renameTarget(TEST_HERE, dir, "worker", "caller-orch", "hijacked")).toThrow(/leased by live orch orch-a/);
    expect(resolveTarget(dir, "worker").name).toBe("worker");
  });

  test("a DEAD foreign holder is not a collision", () => {
    const dir = fixture();
    dead(dir, "zombie-orch");
    agent(dir, "caller-orch");
    agent(dir, "worker", "worker", "zombie-orch");
    acquireLease(dir, "worker", "zombie-orch", 2);
    expect(() => governWrite(daemonState(dir), "worker", { actor: "caller-orch" })).not.toThrow();
    expect(adoptAgent(TEST_HERE, dir, "worker", "caller-orch", { now: () => Date.now() })).toMatchObject({ adopted: true });
  });

  // A1: the lease is the ONLY ownership mechanism. There is no second id space
  // beside it, so what the composer reports as the holder and what the lease
  // trail says cannot disagree — there is nothing left to disagree with.
  test("the composed holder IS the open lease, with nothing beside it", () => {
    const dir = fixture();
    live(dir, "orch-a");
    agent(dir, "worker", "worker");
    expect(holderOf(dir, "worker")).toBeNull();

    acquireLease(dir, "worker", "orch-a", 2);
    expect(holderOf(dir, "worker")).toEqual({ orchId: "orch-a", since: 2 });
    expect(currentLease(dir, "worker")?.orchId).toBe("orch-a");

    releaseLease(dir, "worker", "orch-a", 3);
    expect(holderOf(dir, "worker")).toBeNull();
    // Released is history, not ownership: the trail keeps the holding.
    expect(leaseHistory(dir, "worker")).toHaveLength(1);
  });
});

// C4 - `--steal` is the deliberate override for taking from a LIVE orch.
describe("C4 steal", () => {
  test("adopt refuses a live holder, and --steal takes it", () => {
    const dir = fixture();
    live(dir, "live-orch");
    agent(dir, "new-orch");
    agent(dir, "worker", "worker", "live-orch");
    acquireLease(dir, "worker", "live-orch", 2);
    expect(() => adoptAgent(TEST_HERE, dir, "worker", "new-orch")).toThrow(/leased by live orch/);
    expect(adoptAgent(TEST_HERE, dir, "worker", "new-orch", { steal: true, now: () => 3 })).toMatchObject({ adopted: true });
    expect(currentLease(dir, "worker")?.orchId).toBe("new-orch");
    const prior = row(orm(dir), sql`SELECT release_reason AS reason FROM agent_leases WHERE orch_id = ${"live-orch"}`);
    expect(prior).toMatchObject({ reason: "adopted" });
  });

  test("detach refuses a live holder, and --steal releases it", () => {
    const dir = fixture();
    live(dir, "live-orch");
    agent(dir, "caller-orch");
    agent(dir, "worker", "worker");
    acquireLease(dir, "worker", "live-orch", 2);
    expect(() => detachAgent(TEST_HERE, dir, "worker", "caller-orch")).toThrow(/leased by live orch/);
    expect(detachAgent(TEST_HERE, dir, "worker", "caller-orch", { steal: true, now: () => 3 })).toMatchObject({ released: true });
    expect(currentLease(dir, "worker")).toBeNull();
  });
});

// C4a - agent_leases.id is the fencing token: monotonic, so a woken zombie orch
// carrying a stale one can never clobber the adopter.
describe("C4a fencing token", () => {
  test("lease ids are monotonic across handoff and adoption", () => {
    const dir = fixture();
    agent(dir, "o1"); agent(dir, "o2"); agent(dir, "worker", "worker");
    const first = acquireLease(dir, "worker", "o1", 10);
    const second = adoptLease(dir, "worker", "o2", 20);
    const third = adoptLease(dir, "worker", "o1", 30);
    expect(second).toBeGreaterThan(first);
    expect(third).toBeGreaterThan(second);
    expect(openLeaseId(dir, "worker")).toBe(third);
  });

  test("a stale fence cannot release the current holder's lease", () => {
    const dir = fixture();
    agent(dir, "zombie"); agent(dir, "adopter"); agent(dir, "worker", "worker");
    const stale = acquireLease(dir, "worker", "zombie", 10);
    adoptLease(dir, "worker", "adopter", 20);
    const current = adoptLease(dir, "worker", "zombie", 30);
    expect(stale).not.toBe(current);
    // The zombie wakes holding lease #1 and tries to act on what it believes is
    // still its lease. Same holder id, different lease: the fence refuses it.
    expect(() => releaseLease(dir, "worker", "zombie", 40, stale)).toThrow("stale_fence");
    expect(openLeaseId(dir, "worker")).toBe(current);
    expect(() => releaseLease(dir, "worker", "zombie", 40, current)).not.toThrow();
  });

  test("openLeaseId is null when nothing is leased", () => {
    const dir = fixture();
    agent(dir, "worker", "worker");
    expect(openLeaseId(dir, "worker")).toBeNull();
  });
});

// C4b - reads are never gated.
describe("C4b reads are never gated", () => {
  test("status and events read straight through a live foreign lease", () => {
    const dir = fixture();
    live(dir, "live-orch");
    agent(dir, "worker", "worker");
    acquireLease(dir, "worker", "live-orch", 2);
    expect(leasePayloadFrom("worker", storeLeaseFacts(TEST_HERE, dir))).toEqual({
      lease: { holderId: "live-orch", holderAlive: true },
      leaseKnown: true,
    });
    expect(resolveTarget(dir, "worker").id).toBe("worker");
    expect(currentLease(dir, "worker")?.orchId).toBe("live-orch");
  });
});

// C4c / C4d - names need no uniqueness, and resolving one is a first-class
// operation rather than a per-command lookup.
describe("C4c/C4d name resolution", () => {
  test("duplicate names are legal and an ambiguous target asks for the id", () => {
    const dir = fixture();
    agent(dir, "id-one", "api");
    agent(dir, "id-two", "api");
    expect(resolveTarget(dir, "id-one").id).toBe("id-one");
    let message = "";
    try { resolveTarget(dir, "api"); } catch (error: unknown) { message = error instanceof Error ? error.message : String(error); }
    expect(message).toContain("id-one");
    expect(message).toContain("id-two");
    expect(message).toMatch(/which id/i);
  });

  test("a unique name resolves, and an unknown target is a lookup miss", () => {
    const dir = fixture();
    agent(dir, "abc123", "solo");
    expect(resolveTarget(dir, "solo").id).toBe("abc123");
    expect(() => resolveTarget(dir, "nobody")).toThrow(/No agent matches/);
  });
});

// C4e - spawning requires a name; a self-registering session mints its own.
describe("C4e naming at creation", () => {
  test("a nameless spawn is refused", () => {
    expect(() => resolveSpawnNames(parseCommand("spawn", []), [])).toThrow(/must be named at creation/);
  });

  test("a self-registering session gets <harness>-<first 8 of its id>", () => {
    const dir = fixture();
    const identity = getOrCreateSessionAgent(dir, {
      pid: process.pid, startToken: "token-a", sessionToken: "session-a", harnessId: "pi",
      cwd: dir, label: "pi session", host: TEST_HOST, now: 5,
    });
    const row = resolveTarget(dir, identity.id);
    expect(row.name).toBe(`pi-${identity.id.slice(0, 8)}`);
  });
});

// C4f - an agent may rename ITSELF with no lease in force; renaming another is driving.
describe("C4f self-rename", () => {
  test("an agent renames itself whether or not a lease is in force", () => {
    const dir = fixture();
    live(dir, "live-orch");
    agent(dir, "self", "before");
    expect(renameTarget(TEST_HERE, dir, "self", "self", "after")).toMatchObject({ id: "self", name: "after" });
    acquireLease(dir, "self", "live-orch", 2);
    expect(renameTarget(TEST_HERE, dir, "self", "self", "after-two")).toMatchObject({ name: "after-two" });
    expect(resolveTarget(dir, "self").name).toBe("after-two");
  });

  test("renaming another agent is driving and obeys the lease", () => {
    const dir = fixture();
    live(dir, "live-orch");
    agent(dir, "holder-orch");
    agent(dir, "worker", "worker");
    acquireLease(dir, "worker", "live-orch", 2);
    expect(() => renameTarget(TEST_HERE, dir, "worker", "holder-orch", "taken")).toThrow(/leased by live orch/);
    expect(renameTarget(TEST_HERE, dir, "worker", "live-orch", "taken")).toMatchObject({ name: "taken" });
  });

  test("an invalid name is refused", () => {
    const dir = fixture();
    agent(dir, "self", "before");
    expect(() => renameTarget(TEST_HERE, dir, "self", "self", "Not A Name")).toThrow(/invalid agent name/);
  });
});

// C5 - a transfer must not disturb the agent: no reset, no re-attach, no context loss.
describe("C5 a transfer does not disturb the agent", () => {
  test("adoption writes lease rows and touches nothing else", () => {
    const dir = fixture();
    process.env.ORCH_DIR = dir;
    dead(dir, "old-orch");
    agent(dir, "new-orch");
    agent(dir, "worker", "worker", "old-orch");
    recordProcess(dir, placeHere(TEST_HERE, dir, "worker"), 1, { pid: 424242, startToken: "worker-token" });
    const statusPath = join(presenceAgentDir("worker", dir), "status.json");
    mkdirSync(presenceAgentDir("worker", dir), { recursive: true });
    writeFileSync(statusPath, JSON.stringify({ state: "working", task: "keep me" }));
    acquireLease(dir, "worker", "old-orch", 2);

    const before = {
      agent: row(orm(dir), sql`SELECT * FROM agents WHERE id = ${"worker"}`),
      process: row(orm(dir), sql`SELECT * FROM agent_processes WHERE agent_id = ${"worker"}`),
      status: readFileSync(statusPath, "utf8"),
    };
    expect(adoptAgent(TEST_HERE, dir, "worker", "new-orch", { now: () => 3 })).toMatchObject({ adopted: true });
    expect({
      agent: row(orm(dir), sql`SELECT * FROM agents WHERE id = ${"worker"}`),
      process: row(orm(dir), sql`SELECT * FROM agent_processes WHERE agent_id = ${"worker"}`),
      status: readFileSync(statusPath, "utf8"),
    }).toEqual(before);
  });
});

// C7 - live views group by lease; history groups by provenance.
describe("C7 live by lease, history by provenance", () => {
  test("adoption moves the live view and leaves provenance untouched", () => {
    const dir = fixture();
    dead(dir, "born-orch");
    agent(dir, "adopter-orch");
    agent(dir, "worker", "worker", "born-orch");

    acquireLease(dir, "worker", "born-orch", 2);
    expect(leasesByOrch(dir, "born-orch").map((lease) => lease.agentId)).toEqual(["worker"]);
    expect(leasesByOrch(dir, "adopter-orch")).toEqual([]);

    adoptAgent(TEST_HERE, dir, "worker", "adopter-orch", { now: () => 3 });

    // Live view followed the lease...
    expect(leasesByOrch(dir, "adopter-orch").map((lease) => lease.agentId)).toEqual(["worker"]);
    expect(leasesByOrch(dir, "born-orch")).toEqual([]);
    // ...and the pack, which is provenance, did not move.
    expect(resolveTarget(dir, "worker").spawnedBy).toBe("born-orch");
    expect(packMembers(dir, "born-orch").map((row) => row.id).sort()).toEqual(["born-orch", "worker"]);
    // History is the full lease trail, not just what is open now.
    expect(leaseHistory(dir, "worker").map((lease) => [lease.orchId, lease.releaseReason]))
      .toEqual([["born-orch", "adopted"], ["adopter-orch", null]]);
  });
});

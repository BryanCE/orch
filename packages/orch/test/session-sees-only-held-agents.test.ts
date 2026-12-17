import { hostIdentity } from "../src/hosts/identity.ts";
import type { OrchDir } from "../src/types/core.ts";
import { describe, expect, test } from "bun:test";



import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { cmdStatus } from "../src/commands/status/index.ts";
import { parseStatusOptions, scopeFleetRows } from "../src/commands/status/options.ts";
import { cmdNew } from "../src/commands/lifecycle/reset.ts";
import { cmdRuns } from "../src/commands/runs.ts";
import { upsertRun } from "../src/store/run-rows.ts";
import { resolveTargetFor } from "../src/entities/resolve.ts";
import { ensureHarness, insertAgent } from "../src/store/agent-rows.ts";
import { acquireLease } from "../src/store/lease-rows.ts";
import { orm } from "../src/store/connection.ts";
import { agents } from "../src/db/schema.ts";
import { eq } from "drizzle-orm";
import type { StatusRow } from "../src/protocol/shapes/fleet.ts";
import type { CallerScope } from "../src/commands/status/options.ts";
import { testServices } from "./helpers/services.ts";
import { servedServices } from "./helpers/daemon-state.ts";
import { statusRowFixture } from "./helpers/status-row.ts";
import { rejection } from "./helpers/rejection.ts";
import { errorMessage } from "../src/util.ts";
import { callerCredential } from "../src/identity/credential.ts";
import type { RpcServer } from "../src/types/daemon.ts";

const servers: RpcServer[] = [];

function row(key: string, holderId: string | null, spaceId = "space"): StatusRow {
  return statusRowFixture({
    key, agentId: key, name: key, agent: "pi", spawnedBy: "different-provenance",
    owned: holderId === "session-a",
    lease: holderId === null ? null : { holderId, holderAlive: true },
    model: "pi/model", state: "working", spaceId,
  });
}

const session: CallerScope = { id: "session-a", ceiling: "space", kind: "session" };
const SETTINGS = { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } };

function services(root: OrchDir) {
  return testServices({ orchDir: root, settings: SETTINGS });
}

describe("session agent visibility", () => {
  test("shows the rows marked owned by the current session", () => {
    const rows = [row("held-1", "session-a"), row("held-2", "session-a"), row("foreign", "session-b")];
    expect(scopeFleetRows(rows, { all: false, caller: session }).map((item) => item.key)).toEqual(["held-1", "held-2"]);
  });

  test("an operator sees every agent in every space", () => {
    const operator: CallerScope = { id: null, ceiling: null, kind: "operator" };
    const rows = [row("held-1", "session-a"), row("held-2", "session-a"), { ...row("foreign", "other-space"), owned: true }];
    expect(scopeFleetRows(rows, { all: false, caller: operator }).map((item) => item.key)).toEqual(["held-1", "held-2", "foreign"]);
  });

  test.serial("a session cannot reset a foreign-held agent", async () => {
    const root = tempOrchDir("orch-session-reset-");
    const oldDir = process.env.ORCH_DIR;
    const oldMarker = process.env.PI_CODING_AGENT;
    const oldSession = process.env.PI_SESSION_ID;
    process.env.ORCH_DIR = root;
    process.env.PI_CODING_AGENT = "1";
    process.env.PI_SESSION_ID = "session-token";
    writeSettingsFixture(root, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    ensureHarness(root, "pi", "pi", 1);
    insertAgent(root, { host: hostIdentity(), id: "sessionaaa", name: "session", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 1 });
    insertAgent(root, { host: hostIdentity(), id: "foreignaaa", name: "foreign", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 2 });
    insertAgent(root, { host: hostIdentity(), id: "holderaaa", name: "holder", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 3 });
    orm(root).update(agents).set({ sessionToken: "session-token" }).where(eq(agents.id, "sessionaaa")).run();
    acquireLease(root, "foreignaaa", "holderaaa", 4);
    const served = await servedServices({ orchDir: root, settings: SETTINGS }, servers);
    try {
      let failure: unknown;
      try { await cmdNew(served, ["foreign"]); } catch (error: unknown) { failure = error; }
      expect(failure instanceof Error ? failure.message : String(failure)).toBe("No target matches \"foreign\". Run 'orch status' to list agents.");
    } finally {
      while (servers.length) await servers.pop()!.close();
      if (oldDir === undefined) delete process.env.ORCH_DIR; else process.env.ORCH_DIR = oldDir;
      if (oldMarker === undefined) delete process.env.PI_CODING_AGENT; else process.env.PI_CODING_AGENT = oldMarker;
      if (oldSession === undefined) delete process.env.PI_SESSION_ID; else process.env.PI_SESSION_ID = oldSession;
      removeTempDir(root);
    }
  });

  test.serial("a session cannot read runs by the exact key of a foreign-held agent", async () => {
    const root = tempOrchDir("orch-session-runs-");
    const oldDir = process.env.ORCH_DIR;
    const oldMarker = process.env.PI_CODING_AGENT;
    const oldSession = process.env.PI_SESSION_ID;
    process.env.ORCH_DIR = root;
    process.env.PI_CODING_AGENT = "1";
    process.env.PI_SESSION_ID = "session-token";
    writeSettingsFixture(root, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    ensureHarness(root, "pi", "pi", 1);
    insertAgent(root, { host: hostIdentity(), id: "sessionaaa", name: "session", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 1 });
    insertAgent(root, { host: hostIdentity(), id: "foreignaaa", name: "foreign", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 2 });
    insertAgent(root, { host: hostIdentity(), id: "holderaaa", name: "holder", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 3 });
    orm(root).update(agents).set({ sessionToken: "session-token" }).where(eq(agents.id, "sessionaaa")).run();
    acquireLease(root, "foreignaaa", "holderaaa", 4);
    upsertRun(root, { dispatchId: "foreign-run", agentKey: "foreignaaa", state: "done", startedAt: 5 });
    try {
      const served = await servedServices({ orchDir: root, settings: SETTINGS }, servers);
      const refusal = await cmdRuns(served, ["foreignaaa", "--json"]).then(() => null, (error: unknown) => errorMessage(error));
      expect(refusal).toBe("No target matches \"foreignaaa\". Run 'orch status' to list agents.");
    } finally {
      while (servers.length) await servers.pop()!.close();
      if (oldDir === undefined) delete process.env.ORCH_DIR; else process.env.ORCH_DIR = oldDir;
      if (oldMarker === undefined) delete process.env.PI_CODING_AGENT; else process.env.PI_CODING_AGENT = oldMarker;
      if (oldSession === undefined) delete process.env.PI_SESSION_ID; else process.env.PI_SESSION_ID = oldSession;
      removeTempDir(root);
    }
  });

  test.serial("a session cannot widen status with --all", async () => {
    const root = tempOrchDir("orch-session-status-");
    const oldDir = process.env.ORCH_DIR;
    const oldMarker = process.env.PI_CODING_AGENT;
    const oldSession = process.env.PI_SESSION_ID;
    process.env.ORCH_DIR = root;
    process.env.PI_CODING_AGENT = "1";
    // A session names itself; one that names nothing is refused before it is ever scoped.
    process.env.PI_SESSION_ID = "session-token";
    try {
      const served = await servedServices({ orchDir: root, settings: SETTINGS }, servers);
      let failure: unknown;
      try {
        await cmdStatus(served, parseStatusOptions(["--all"]));
      } catch (error: unknown) {
        failure = error;
      }
      expect(failure instanceof Error ? failure.message : String(failure)).toBe(
        "--all is operator-only: a driving session may only touch agents it holds.",
      );
    } finally {
      while (servers.length) await servers.pop()!.close();
      if (oldDir === undefined) delete process.env.ORCH_DIR; else process.env.ORCH_DIR = oldDir;
      if (oldMarker === undefined) delete process.env.PI_CODING_AGENT; else process.env.PI_CODING_AGENT = oldMarker;
      if (oldSession === undefined) delete process.env.PI_SESSION_ID; else process.env.PI_SESSION_ID = oldSession;
      removeTempDir(root);
    }
  });

  test.serial("a session cannot resolve a foreign target, even when it shares provenance", async () => {
    const root = tempOrchDir("orch-session-visibility-");
    const oldDir = process.env.ORCH_DIR;
    const oldMarker = process.env.PI_CODING_AGENT;
    const oldSession = process.env.PI_SESSION_ID;
    process.env.ORCH_DIR = root;
    process.env.PI_CODING_AGENT = "1";
    process.env.PI_SESSION_ID = "session-token";
    writeSettingsFixture(root, { enabled: { adapters: ["pi"], backends: ["headless"] }, defaults: { adapter: "pi", backend: "headless" } });
    ensureHarness(root, "pi", "pi", 1);
    insertAgent(root, { host: hostIdentity(), id: "sesshold1a", name: "session", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 1 });
    insertAgent(root, { host: hostIdentity(), id: "heldagent1", name: "held-one", spawnedBy: "sesshold1a", harnessId: "pi", cwd: root, createdAt: 2 });
    insertAgent(root, { host: hostIdentity(), id: "foreigntag1", name: "foreign", spawnedBy: "sesshold1a", harnessId: "pi", cwd: root, createdAt: 3 });
    insertAgent(root, { host: hostIdentity(), id: "otherhold1a", name: "other", spawnedBy: null, harnessId: "pi", cwd: root, createdAt: 4 });
    orm(root).update(agents).set({ sessionToken: "session-token" }).where(eq(agents.id, "sesshold1a")).run();
    acquireLease(root, "heldagent1", "sesshold1a", 4);
    acquireLease(root, "foreigntag1", "otherhold1a", 5);
    try {
      const credential = callerCredential((name: string) => process.env[name]);
      expect((await resolveTargetFor(root, services(root).settings.current(), credential, "held-one")).key).toBe("heldagent1");
      expect((await rejection(resolveTargetFor(root, services(root).settings.current(), credential, "foreign"))).message).toContain("No target matches \"foreign\". Run 'orch status' to list agents.");
    } finally {
      if (oldDir === undefined) delete process.env.ORCH_DIR; else process.env.ORCH_DIR = oldDir;
      if (oldMarker === undefined) delete process.env.PI_CODING_AGENT; else process.env.PI_CODING_AGENT = oldMarker;
      if (oldSession === undefined) delete process.env.PI_SESSION_ID; else process.env.PI_SESSION_ID = oldSession;
      removeTempDir(root);
    }
  });
});

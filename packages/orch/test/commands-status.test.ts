import { hostIdentity } from "../src/hosts/identity.ts";
import { describe, expect, test } from "bun:test";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { displayStatusState, filterRowKeys, formatNoRowsMessage, formatSpace, parseStatusOptions, scopeFleetRows } from "../src/commands/status/options.ts";
import { normalizeStatusRow, readStatusResult, resolveStatusAgent, rowCounts } from "../src/commands/status/fetch.ts";
import { formatStatusTable } from "../src/commands/status/table.ts";
import { fleetNames, statusRowFromEntity } from "../src/daemon/server/fleet-rows.ts";
import { ownerLabel } from "../src/commands/status/table.ts";
import { modelShort } from "../src/policy/thinking.ts";
import { deriveDriveState, fleetLeaseFacts } from "../src/agent/drive-state.ts";
import { computeFleetCapacity, formatCapacityLine } from "../src/policy/capacity.ts";
import { ensureHarness, insertAgent } from "../src/store/agent-rows.ts";
import { acquireLease, releaseLease } from "../src/store/lease-rows.ts";
import { operatorDir, seedLiveProcess } from "./helpers/agent.ts";
import { testHost } from "./helpers/host.ts";
import type { Entity } from "../src/protocol/shapes/fleet.ts";
import type { StatusRow } from "../src/protocol/shapes/fleet.ts";
import type { CallerScope } from "../src/commands/status/options.ts";
import { presenceEntryFixture, statusRow } from "./helpers/presence.ts";
import { agentViewFixture } from "./helpers/views.ts";
import { fleetFixture, statusRowFixture } from "./helpers/status-row.ts";
import { servedServices } from "./helpers/daemon-state.ts";
import type { RpcServer } from "../src/types/daemon.ts";

/** A complete Entity, so a fixture never has to lie to the compiler. */
function entityFixture(overrides: Partial<Entity> = {}): Entity {
  return {
    key: "appagent01", paneId: "app:p1", managed: true, name: "worker", tabLabel: "app", agent: "pi",
    focused: true, backendStatus: null, backend: "herdr", sessionPath: null, presenceOnly: false, ended: false, space: "local", host: hostIdentity(),
    presence: presenceEntryFixture({
      key: "appagent01",
      status: statusRow({
        agentId: "appagent01", state: "working", task: "build the thing", lastText: "on it",
        cost: 2.5, contextPercent: 33, modelProvider: "openai-codex", modelId: "gpt-5.6",
        thinking: "medium", tokensIn: 10, turns: 4,
      }),
    }),
    ...overrides,
  };
}

const seededEntity = entityFixture();
const syntheticOrchDir: OrchDir = orchDirAt("/tmp");

function composedRow(
  entity: Entity,
  views: Parameters<typeof statusRowFromEntity>[1],
  questionOf: (agentId: string) => string | undefined = () => undefined,
): StatusRow {
  return statusRowFromEntity(entity, views, fleetLeaseFacts(syntheticOrchDir, views), questionOf, () => undefined, () => null, syntheticOrchDir, null);
}

describe("commands/status", () => {
  test("renders forms and preserves them in JSON rows", () => {
    const rows = [
      statusRowFixture({ key: "terminal", name: "terminal", agent: "pi", form: "tui" }),
      statusRowFixture({ key: "unset", name: "unset", agent: "pi", form: null }),
    ];
    for (const human of [false, true]) {
      const lines = formatStatusTable(fleetFixture(rows), { all: false, host: false, human, columns: new Set() }).split("\n");
      expect(lines.find((line) => line.includes("FORM"))).toMatch(/(?:AGENT|HARNESS)\s+FORM/);
      expect(lines.find((line) => line.includes("terminal"))).toMatch(/pi\s+tui\s/);
      expect(lines.find((line) => line.includes("unset"))).toMatch(/pi\s+-\s/);
    }
    const json = JSON.stringify({ rows: rows.map((row) => filterRowKeys(row, parseStatusOptions(["--json"]).hide.columns)) });
    expect(JSON.parse(json)).toMatchObject({ rows: [{ form: "tui" }, { form: null }] });
    const views = new Map([[seededEntity.key, agentViewFixture(seededEntity.key, { form: "tui" })]]);
    expect(composedRow(seededEntity, views).form).toBe("tui");
    expect(composedRow(seededEntity, new Map()).form).toBeNull();
  });
  test("reads fleet rows from the served daemon", async () => {
    const directory = tempOrchDir("orch-status-daemon-");
    const servers: RpcServer[] = [];
    try {
      const services = await servedServices({ orchDir: directory, settings: { defaults: { adapter: "pi", backend: "headless" } } }, servers);
      const result = await readStatusResult(services, parseStatusOptions([]), { id: null, ceiling: null, kind: "operator" });
      expect(result.rows).toEqual([]);
      expect(result.backendAnswered).toBe(false);
    } finally {
      while (servers.length) await servers.pop()!.close();
      removeTempDir(directory);
    }
  });

  test("empty message reports the live agents outside the caller's ownership", () => {
    const noRoots = { terminals: { yours: false, others: 0 }, sessions: { yours: false, others: 0 } };
    expect(formatNoRowsMessage({ otherLive: 3, roots: noRoots })).toBe("you hold 0 agents; 3 live agents belong to other orchs\n");
    expect(formatNoRowsMessage({ otherLive: 1, roots: noRoots })).toBe("you hold 0 agents; 1 live agent belongs to other orchs\n");
    // A terminal or a harness session is a root, nobody's agent: only spawned agents another orch holds count.
    const rows = [
      statusRowFixture({ key: "op", kind: "operator", owned: false, alive: true }),
      statusRowFixture({ key: "sess", kind: "session", owned: false, alive: true }),
      statusRowFixture({ key: "theirs", kind: "agent", owned: false, alive: true }),
      statusRowFixture({ key: "mine", kind: "agent", owned: true, alive: true }),
    ];
    const counts = rowCounts(rows, "op");
    expect(counts.otherLive).toBe(1);
    // The roots are named plainly: the caller's own terminal is said to be the caller's.
    expect(counts.roots).toEqual({ terminals: { yours: true, others: 0 }, sessions: { yours: false, others: 1 } });
    expect(formatNoRowsMessage({ otherLive: counts.otherLive, roots: counts.roots })).toBe("you hold 0 agents; 1 terminal: yours; 1 harness session: 1 other; 1 live agent belongs to other orchs\n");
  });

  test("dead rows never display stale live state", () => {
    expect(displayStatusState({ state: "working", alive: false, exited: false })).toBe("exited");
    expect(displayStatusState({ state: "working", alive: true, exited: false })).toBe("working");
  });
  test("shared row boundary normalizes stale state for every renderer", () => {
    const row = statusRowFixture({ key: "dead", state: "working", alive: false, exited: false });
    expect(normalizeStatusRow(row)).toMatchObject({ state: "exited" });
  });
  test("a human at a terminal has no identity to narrow by and no space to be held inside", () => {
    const row = (key: string, spaceId: string): StatusRow => statusRowFixture({ key, spaceId });
    expect(scopeFleetRows([row("a", "w1"), row("b", "w2")], { all: false }).map((r) => r.key)).toEqual(["a", "b"]);
  });
  test("the key --agent resolved to narrows to its one row, exited or not", () => {
    const rows = [
      statusRowFixture({ key: "k1", agentId: "k1", name: "ctx-edges", paneId: "%1" }),
      statusRowFixture({ key: "k2", agentId: "k2", name: "gone", paneId: "%2", alive: false, exited: true }),
    ];
    const keys = (agentKey: string): string[] => scopeFleetRows(rows, { all: false, agentKey }).map((r) => r.key);
    expect(keys("k1")).toEqual(["k1"]);
    expect(keys("k2")).toEqual(["k2"]);
    expect(keys("gone")).toEqual([]);
    expect(scopeFleetRows(rows, { all: false, agentKey: "k2", hide: new Set(["exited"]) })).toEqual([]);
  });
  test("--agent resolves a name through orchd to the agent's key", async () => {
    const directory = operatorDir("orch-status-agent-");
    const servers: RpcServer[] = [];
    try {
      ensureHarness(directory, "pi", "Pi", 1);
      insertAgent(directory, { host: hostIdentity(), id: "agentbee01", harnessId: "pi", cwd: "/repo", name: "bee", createdAt: 1 });
      const services = await servedServices({ orchDir: directory, settings: { defaults: { adapter: "pi", backend: "headless" } } }, servers);
      expect(await resolveStatusAgent(services, parseStatusOptions(["--agent=bee"]))).toBe("agentbee01");
      expect(await resolveStatusAgent(services, parseStatusOptions([]))).toBeUndefined();
    } finally {
      while (servers.length) await servers.pop()!.close();
      removeTempDir(directory);
    }
  });

  test("--hide splits column names from states; --only keeps just its states", () => {
    const options = parseStatusOptions(["--hide=owner,done", "--only=working,idle", "--all"]);
    expect(options.hide).toEqual({ columns: new Set(["owner"]), states: new Set(["done"]) });
    expect(options.only).toEqual(new Set(["working", "idle"]));
    expect(options.all).toBe(true);
    const rows = [statusRowFixture({ key: "busy", state: "working" }), statusRowFixture({ key: "asked", state: "blocked" })];
    expect(scopeFleetRows(rows, { all: false, only: options.only }).map((r) => r.key)).toEqual(["busy"]);
  });
  test("a stray word is a usage error built from the spec", () => {
    expect(() => parseStatusOptions(["extra"])).toThrow("usage: orch status");
  });

  describe("an agent sees its live owned agents", () => {
    const orch: CallerScope = { id: "orch1", ceiling: "w1", kind: "session" };
    const rows = [
      statusRowFixture({ key: "orch1", name: "orchestrator", spaceId: "w1", owned: true }),
      statusRowFixture({ key: "child", spaceId: "w1", spawnedBy: "orch1", owned: true }),
      statusRowFixture({ key: "grandchild", spaceId: "w1", spawnedBy: "child", owned: true }),
      statusRowFixture({ key: "adopted", spaceId: "w1", lease: { holderId: "orch1", holderAlive: true }, owned: true }),
      statusRowFixture({ key: "foreign", spaceId: "w1", spawnedBy: "orch2", owned: false }),
      statusRowFixture({ key: "dead", spaceId: "w1", owned: true, alive: false, exited: true }),
      statusRowFixture({ key: "elsewhere", spaceId: "w2", owned: true }),
    ];

    test("the caller appears first, followed by its live descendants and adopted agents", () => {
      expect(scopeFleetRows(rows, { all: false, caller: orch }).map((r) => r.key)).toEqual(["orch1", "child", "grandchild", "adopted"]);
    });

    test("--all keeps the existing space ceiling", () => {
      expect(scopeFleetRows(rows, { all: true, caller: orch }).map((r) => r.key)).toEqual(["orch1", "child", "grandchild", "adopted", "foreign"]);
    });
  });
  test("derives status row fields from seeded presence", () => {
    const entity = entityFixture({
      key: "hless00001", paneId: null, name: null, tabLabel: null, focused: false,
      presenceOnly: true, space: "local",
      presence: {
        key: "hless00001", liveness: "alive", result: "answer",
        status: statusRow({ agentId: "hless00001", state: "working", task: "task", cost: 1.25, contextPercent: 42 }),
      },
    });
    const row = composedRow(entity, new Map());
    expect(row).toMatchObject({ agent: "pi", state: "working", task: "task", lastText: "answer", cost: 1.25, ctxPercent: 42, exited: false });
  });
  test("marks dead presence as exited", () => {
    const entity = entityFixture({
      key: "hless00001", paneId: null, name: null, tabLabel: null, focused: false,
      presenceOnly: true, space: "local",
      presence: {
        key: "hless00001", liveness: "dead", result: null,
        status: statusRow({ agentId: "hless00001", state: "working" }),
      },
    });
    const row = composedRow(entity, new Map());
    expect(row).toMatchObject({ state: "exited", exited: true });
    // The shared row is consumed by both table and JSON renderers.
    expect(row).toMatchObject({ state: "exited", alive: false });
  });
  test("asking presence is surfaced as a question while still reporting live state", () => {
    const entity = entityFixture({
      presence: presenceEntryFixture({
        status: statusRow({ agentId: "appagent01", state: "asking", blockedMessage: "Need approval", task: "ignored task" }),
      }),
    });
    const row = composedRow(entity, new Map(), () => undefined);
    expect(row).toMatchObject({ state: "asking", exited: false, task: "Q: Need approval", alive: true });
  });
  test("shared status row carries presence-derived fields", () => {
    const row = composedRow(seededEntity, new Map());
    expect(row).toMatchObject({
      key: "appagent01", paneId: "app:p1", name: "worker", tab: "app", agent: "pi",
      focused: true, model: "openai-codex/gpt-5.6:medium",
      state: "working", stateFallback: false, exited: false, cost: 2.5, ctxPercent: 33,
      task: "build the thing", lastText: "on it", tokens: { input: 10 },
      spaceId: "local",
    });
    expect(modelShort(row.model)).toBe("gpt-5.6:medium");
    expect(modelShort("anthropic/claude-opus-5-5:high")).toBe("claude-opus-5-5:high");
    expect(row.host).toEqual(hostIdentity());
  });

  // The status OWNER column answers the current driving lease and never falls
  // back to spawning provenance.
  test("status owner ignores spawning provenance when no lease exists", () => {
    // Keyed by the MINTED ID, never by the pane-bearing presence key: the key
    // welds environment onto identity, and the store is keyed by the id alone.
    const spawned = new Map([["appagent01", agentViewFixture("appagent01", { spawnedBy: "orch-a", spawnedByName: "orch-a", heldBy: null })]]);
    const label = (views: Parameters<typeof statusRowFromEntity>[1]): string | null => {
      const row = composedRow(seededEntity, views);
      return ownerLabel(row, fleetNames([row], views, {}));
    };
    expect(label(spawned)).toBe("no orch driving it");
    expect(label(new Map())).toBe("no orch driving it");
  });
  test("lease-backed status attribution distinguishes my lease, another lease, and unleased rows", () => {
    const dir = tempOrchDir("orch-status-");
    try {
      ensureHarness(dir, "pi", "pi", 1);
      insertAgent(dir, { host: hostIdentity(), id: "me", harnessId: "pi", cwd: "/tmp", name: "Orchestrator", createdAt: 1 });
      insertAgent(dir, { host: hostIdentity(), id: "worker0001", harnessId: "pi", cwd: "/tmp", name: "worker", createdAt: 1 });
      insertAgent(dir, { host: hostIdentity(), id: "other", harnessId: "pi", cwd: "/tmp", name: "other", createdAt: 1 });
      const key = "worker0001";
      seedLiveProcess(dir, "me", 1);
      acquireLease(dir, "worker0001", "me", 2);
      expect(deriveDriveState(key, { directory: dir, currentOrchId: "me" })).toMatchObject({ kind: "leased", owner: "Orchestrator", mine: true });
      releaseLease(dir, "worker0001", "me", 3);
      expect(deriveDriveState(key, { directory: dir, currentOrchId: "me" })).toMatchObject({ kind: "unleased", owner: "no orch driving it", mine: false });
      acquireLease(dir, "worker0001", "other", 4);
      expect(deriveDriveState(key, { directory: dir, currentOrchId: "me" })).toMatchObject({ kind: "unleased", owner: "no orch driving it (holder gone)", mine: false });
    } finally {
      removeTempDir(dir);
    }
  });
  test("default table separates minted identity from pane environment", () => {
    const table = formatStatusTable(fleetFixture([
      statusRowFixture({ key: "headless-id", agentId: "headless-id", paneId: null, name: "headless" }),
      statusRowFixture({ key: "leased-id", agentId: "leased-id", paneId: "%7", name: "leased", lease: { holderId: "orch", holderAlive: true } }),
    ], { agents: { orch: "Orchestrator" } }), { all: false, host: false, columns: new Set() });
    expect(table).toContain("ID");
    expect(table).toContain("ENV");
    expect(table).toContain("headless-id");
    expect(table).toContain("leased-id");
    expect(table).toContain("headless");
    expect(table).toContain("%7");
    expect(table).not.toContain("%7  leased-id");
  });

  test("marks the caller as orchestrator when it owns another live row", () => {
    const table = formatStatusTable(fleetFixture([
      statusRowFixture({ key: "caller", name: "boss", owned: true }),
      statusRowFixture({ key: "worker", name: "worker", owned: true }),
    ]), { all: false, host: false, callerId: "caller", columns: new Set() });
    expect(table).toContain("boss (you, orch)");
  });

  test("status omits owner details when every other row is held by the caller", () => {
    const table = formatStatusTable(fleetFixture([
      statusRowFixture({ key: "caller", name: "boss", owned: true }),
      statusRowFixture({ key: "worker", name: "worker", owned: true, lease: { holderId: "caller", holderAlive: true } }),
    ], { agents: { caller: "boss" } }), { all: false, host: false, callerId: "caller", columns: new Set() });
    expect(table).not.toContain("OWNER");
    expect(table).not.toContain("owner:");
  });

  test("human table shows harness and working directory facts", () => {
    const table = formatStatusTable(fleetFixture([statusRowFixture({ name: "worker", agent: "claude", cwd: "/repo", worktree: "feature", branch: "main", lease: { holderId: "orch", holderAlive: true } })], { agents: { orch: "Orchestrator" } }), { all: false, host: false, human: true, columns: new Set() });
    expect(table).toContain("HARNESS");
    expect(table).toContain("CWD");
    expect(table).toContain("WORKTREE");
    expect(table).toContain("claude");
    expect(table).toContain("/repo");
  });

  test("a row with no stored process has no pid and still names the host it runs on", () => {
    const row = composedRow(seededEntity, new Map());
    expect(row.pid).toBeNull();
    expect(row.host).toEqual(seededEntity.host);
  });

  test("a row carries its kind, creation instant, and the stored process and host", () => {
    const views = new Map([[seededEntity.key, agentViewFixture(seededEntity.key, { kind: "session", createdAt: 42 })]]);
    const host = testHost("bryan-swe-id", "BRYAN-SWE", "windows");
    const row = statusRowFromEntity({ ...seededEntity, host }, views, fleetLeaseFacts(syntheticOrchDir, views), () => undefined,
      () => ({ pid: 4242, offline: null }), () => null, syntheticOrchDir, null);
    expect(row).toMatchObject({ kind: "session", createdAt: 42, pid: 4242, host });
  });
  test("capacity footer uses configured caps and shows one pack per root", () => {
    const laptop = testHost("laptop-id", "laptop");
    const root = agentViewFixture("root", { name: "root", rootAgentId: "root", environment: { space: "main", host: laptop } });
    const child = agentViewFixture("child", { name: "child", rootAgentId: "root", spawnedBy: "root", environment: { space: "main", host: laptop } });
    const other = agentViewFixture("other", { name: "other", rootAgentId: "other", environment: { space: "main", host: laptop } });
    const views = new Map([root, child, other].map((view) => [view.id, view]));
    const presence = new Map([root, child, other].map((view) => [view.id, presenceEntryFixture({ key: view.id, liveness: "alive" })]));
    const capacity = computeFleetCapacity(views, presence, {
      fleet: { max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 3, max_agents_per_space: { main: 6 }, max_agents_total: 10, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false, orch_peers: false },
      spaces: { main: "main" },
    }, laptop);
    expect(capacity.packs).toEqual([
      { root: { id: "other", name: "other" }, used: 1, cap: 10 },
      { root: { id: "root", name: "root" }, used: 2, cap: 10 },
    ]);
    expect(formatCapacityLine(capacity, "root")).toBe("pack you 2/10 - space main 3/6 - host laptop 3/10");
  });

  test("formats workspace labels", () => {
    expect(formatSpace("w", "Workspace")).toBe("Workspace (w)");
    expect(formatSpace(null, null)).toBe("-");
  });
});

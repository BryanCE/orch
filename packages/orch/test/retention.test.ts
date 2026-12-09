import { settingsForProjects } from "../src/settings/project.ts";
import { recordingLogger } from "./helpers/logger.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { existsSync, mkdirSync, writeFileSync, utimesSync } from "node:fs";

import { join } from "node:path";
import { runWorkLoop } from "../src/daemon/server/work-loop.ts";
import { createWakeSignal } from "../src/daemon/server/wake.ts";
import { SETTINGS_DEFAULTS, SETTINGS_SCHEMA, settingsPath } from "../src/settings/schema.ts";
import { fileSettingsManager, inMemorySettingsManager } from "../src/settings/manager.ts";
import { appendEvent } from "../src/store/event-rows.ts";
import { insertOutboxMessage, markOutboxDelivered } from "../src/store/outbox-rows.ts";
import { addTask, claimTask, recordTaskDone } from "../src/queue.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { selectRuns, upsertRun } from "../src/store/run-rows.ts";
import { ORCH_LOG_MAX_BYTES, sweepExpiredRows } from "../src/daemon/server/retention.ts";
import { acquireLease } from "../src/store/lease-rows.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { seedStatus } from "./helpers/presence.ts";
import { seedAgent, seedAgentRow, seedLiveProcess } from "./helpers/agent.ts";
import { agentById } from "../src/store/agent-rows.ts";
import { ensurePresenceAgentDir } from "../src/presence/history.ts";
import { reapDeadAgentRecords } from "../src/presence/store.ts";
import type { RunRecord } from "../src/types/store.ts";
import type { OrchSettings } from "../src/types/settings.ts";
import { sql } from "drizzle-orm";
import type { BridgeMessage } from "../src/shared/bridge-message.ts";
import { testDaemonServices } from "./helpers/services.ts";

const message = (text: string): BridgeMessage => ({ action: "dispatch", text });

import { row } from "./helpers/rows.ts";
const directories: OrchDir[] = [];

function fixture(): OrchDir {
  const orchDir = tempOrchDir("orch-retention-");
  directories.push(orchDir);
  orm(orchDir);
  return orchDir;
}

function settingsFixture(days: Partial<OrchSettings["retention"]> = {}): OrchSettings {
  return {
    runtime: "node",
    enabled: { adapters: ["pi"], backends: [] },
    defaults: { ...SETTINGS_DEFAULTS.defaults, models: {} },
    fleet: { max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, max_agents_per_space: {}, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false, orch_peers: false },
    mail: { to_spawner: "prompt", to_worker: "prompt", to_orch: "prompt-unless-focused" },
    models: { allowed: {}, preferred: {} },
    workers: { inherit_mcp: false, inherit_skills: false, builtin_tools: true, allow_tools: [], verify_commands: [], compact_at_tokens: {} },
    orchs: { ...SETTINGS_DEFAULTS.orchs },
    agents: { writable_settings: [...SETTINGS_DEFAULTS.agents.writable_settings] },
    queue: { max_retries: 1, dispatch_concurrency: 4 },
    logging: { ...SETTINGS_DEFAULTS.logging },
    lock: { retries: 50, interval_ms: 100, stale_ms: 10_000 },
    retention: { ended_agents_days: 90, ended_agent_rows_ms: 3_600_000, queue_days: 14, events_days: 7, runs_days: 30, outbox_days: 7, control_outcomes_days: 30, logs_days: 7, ...days },
    monitor: SETTINGS_DEFAULTS.monitor,
    monitor_tool: SETTINGS_DEFAULTS.monitor_tool,
    timeouts: { dispatch_ack_ms: 10_000, wait_ms: 300_000, adapter_command_ms: 60_000, notify_ms: 3_000, spawn_attach_ms: 60_000, spawn_attach_poll_ms: 500, lock_wait_ms: 180_000, lock_poll_ms: 1_000, reset_ready_ms: 75_000, reset_poll_ms: 250, daemon_probe_ms: 10_000, acp_probe_ms: 5_000, server_ready_ms: 30_000, session_close_ms: 2_000, abort_gap_ms: 500, machine_ms: 600_000 },
    servers: { idle_ms: 30_000, silence_ms: 45_000, reconnect_ms: 1_000, backfill_messages: 50 },
    notify: [],
    notification: SETTINGS_DEFAULTS.notification,
    locked_commands: { commands: [], applies_to: ["orch", "slave"] },
    gated_commands: [],
    denied_commands: { commands: [], applies_to: ["slave"] },
    settings_file: { typo_max_edits: 2 },
    project: { file: ".orch/settings.json" },
    hosts: {},
    links: SETTINGS_DEFAULTS.links,
    attach: SETTINGS_DEFAULTS.attach,
    spaces: {},
    daemon: { tcp_port: 3716, outbox_drain_ms: 1000, work_tick_ms: 5_000, liveness_poll_ms: 5_000, report_timeout_ms: 500, bridge_reconnect_ms: 1000, outbox_max_attempts: 120, subscriber_queue_bytes: 8_388_608, harness_event_batch_ms: 1_000, harness_event_chars: 200 },
    doctor: { unclaimed_after_ms: 120_000 },
    grants: { key_name: "garm", challenge_ttl_ms: 120_000, call_timeout_ms: 10_000, approval_ttl_ms: 600_000 },
      update: { check: true, channel: "beta", registry_url: "https://registry.npmjs.org", fetch_timeout_ms: 10_000, install_command: ["npm", "install", "-g"], install_timeout_ms: 300_000 },
    pty: SETTINGS_DEFAULTS.pty,
    tiling: { first_split: "rows" },
    worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
    counts: { tail: 20, peek: 25 },
    council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
    skills: { install: true, store: "~/.agents/skills", link: [] },
  };
}

function seedQueueTask(dir: OrchDir, text: string, state: "queued" | "claimed" | "done", ts: string): void {
  const db = orm(dir);
  db.run(sql`INSERT OR IGNORE INTO harnesses(id,name) VALUES ('pi','Pi')`);
  if (!agentById(dir, "queue-agent")) seedAgentRow(dir, { id: "queue-agent", cwd: "/tmp", createdAt: NOW.getTime(), kind: "session" });
  const task = addTask(dir, text, {}, "queue-agent");
  db.run(sql`UPDATE tasks SET created_at=${Date.parse(ts)} WHERE id=${task.id}`);
  if (state !== "queued") {
    claimTask(dir, task.id, "queue-agent", `${text}-dispatch`);
    if (state === "done") {
      recordTaskDone(dir, task.id);
      const until = Date.parse(ts);
      db.run(sql`UPDATE task_attempts SET since=${until - 1}, until=${until} WHERE task_id=${task.id}`);
    }
  }
}

function run(dispatchId: string, startedAt: string): RunRecord {
  return { dispatchId, agentKey: "agent", state: "done", startedAt: Date.parse(startedAt) };
}

const NOW = new Date("2026-02-01T00:00:00.000Z");
const OLD = Date.parse("2026-01-20T00:00:00.000Z");
const RECENT = Date.parse("2026-01-31T00:00:00.000Z");

/** The agent's presence directory, created so the sweep has a directory to remove or keep. */
function presenceDir(orchDir: OrchDir, key: string): string {
  const dir = ensurePresenceAgentDir(key, orchDir);
  if (dir === undefined) throw new Error(`presence dir for ${key} was not created`);
  return dir;
}

/** Give a history directory one JSONL file and set every mtime in it to one instant. */
function touchHistory(dir: string, at: Date): void {
  writeFileSync(join(dir, "status.jsonl"), "{}\n");
  utimesSync(join(dir, "status.jsonl"), at, at);
  utimesSync(dir, at, at);
}

/** Move every recorded instant of a seeded agent to one point in time. */
function ageAgent(orchDir: OrchDir, key: string, at: number): void {
  const db = orm(orchDir);
  db.run(sql`UPDATE agents SET created_at=${at} WHERE id=${key}`);
  db.run(sql`UPDATE agent_status SET updated_at=${at}, finished_at=NULL WHERE agent_id=${key}`);
}

afterEach(() => {
  closeAllStores();
  while (directories.length > 0) removeTempDir(directories.pop()!);
});

describe("retention sweep", () => {
  test("retention windows are independently configurable", () => {
    const orchDir = fixture();
    writeFileSync(settingsPath(orchDir), JSON.stringify({
      schemaVersion: SETTINGS_SCHEMA, runtime: "node", retention: { runs_days: 3 },
    }));
    const retention = fileSettingsManager(orchDir).currentOrNull()!.retention;
    expect(retention.runs_days).toBe(3);
    expect(retention.ended_agents_days).toBe(90);
    expect(retention.queue_days).toBe(14);
    expect(retention.events_days).toBe(7);
    expect(retention.outbox_days).toBe(7);
    expect(retention.logs_days).toBe(7);
  });

  test("a null ended_agents_days is the user's own choice, never the default", () => {
    const orchDir = fixture();
    writeFileSync(settingsPath(orchDir), JSON.stringify({
      schemaVersion: SETTINGS_SCHEMA, runtime: "node", retention: { ended_agents_days: null },
    }));
    expect(fileSettingsManager(orchDir).currentOrNull()!.retention.ended_agents_days).toBeNull();
  });
  test("uses each table's own window and keeps queued and claimed tasks", () => {
    const orchDir = fixture();
    seedQueueTask(orchDir, "queue-old", "done", "2026-01-01T00:00:00.000Z");
    seedQueueTask(orchDir, "queue-new", "done", "2026-01-25T00:00:00.000Z");
    seedQueueTask(orchDir, "queued-old", "queued", "2026-01-01T00:00:00.000Z");
    seedQueueTask(orchDir, "claimed-old", "claimed", "2026-01-01T00:00:00.000Z");
    insertOutboxMessage(orchDir, { id: "out-old", target: "x", payload: message("old"), createdAt: Date.parse("2026-01-20T00:00:00.000Z") });
    insertOutboxMessage(orchDir, { id: "out-new", target: "x", payload: message("new"), createdAt: Date.parse("2026-01-28T00:00:00.000Z") });
    markOutboxDelivered(orchDir, "out-old");
    markOutboxDelivered(orchDir, "out-new");
    appendEvent(orchDir, Date.parse("2026-01-20T00:00:00.000Z"), { id: "event-old" });
    appendEvent(orchDir, Date.parse("2026-01-30T00:00:00.000Z"), { id: "event-new" });
    upsertRun(orchDir, run("run-old", "2025-12-20T00:00:00.000Z"));
    upsertRun(orchDir, run("run-new", "2026-01-20T00:00:00.000Z"));
    expect(sweepExpiredRows(orchDir, settingsFixture({ queue_days: 14, events_days: 3, runs_days: 30, outbox_days: 7 }), NOW, testLogger)).toEqual({
      queue: 1, outbox: 1, control_outcomes: 0, events: 1, runs: 1, ended_agents: 0, logs: 0,
    });
    expect(orm(orchDir).all(sql`SELECT id FROM tasks ORDER BY id`)).toHaveLength(3);
    expect(orm(orchDir).all(sql`SELECT id FROM outbox ORDER BY id`)).toHaveLength(1);
    expect(orm(orchDir).all(sql`SELECT seq FROM events`)).toHaveLength(1);
    expect(selectRuns(orchDir)).toHaveLength(1);
  });

  test("returns zero counts when every row is inside its window", () => {
    const orchDir = fixture();
    seedQueueTask(orchDir, "queue", "done", "2026-01-31T00:00:00.000Z");
    expect(sweepExpiredRows(orchDir, settingsFixture(), NOW, testLogger)).toEqual({ queue: 0, outbox: 0, control_outcomes: 0, events: 0, runs: 0, ended_agents: 0, logs: 0 });
  });

  test("continues sweeping when one table delete fails", () => {
    const orchDir = fixture();
    appendEvent(orchDir, Date.parse("2020-01-01T00:00:00.000Z"), { old: true });
    upsertRun(orchDir, run("old-run", "2020-01-01T00:00:00.000Z"));
    orm(orchDir).run(sql.raw("DROP TABLE tasks"));

    const counts = sweepExpiredRows(orchDir, settingsFixture({ events_days: 1, runs_days: 1 }), NOW, testLogger);
    expect(counts.queue).toBe(0);
    expect(counts.events).toBe(1);
    expect(counts.runs).toBe(1);
  });

  // A1: a gone agent is reaped by its IDENTITY. Its environment, its lease and
  // its worktree are satellites of that id and go with it; nothing is keyed by a
  // pane, so nothing survives because a presence directory was never created.
  test("reaps a gone agent by identity, taking every satellite with it", () => {
    const orchDir = fixture();
    const agentId = "expirednop";
    const holder = "holderorch";
    const old = "2026-01-20T00:00:00.000Z";
    const db = orm(orchDir);
    db.run(sql`INSERT OR IGNORE INTO harnesses(id,name) VALUES ('pi','Pi')`);
    db.run(sql`INSERT OR IGNORE INTO plexers(id,name) VALUES ('headless','headless')`);
    seedAgentRow(orchDir, { id: holder, cwd: "/tmp", createdAt: Date.parse(old), kind: "session" });
    seedLiveProcess(orchDir, holder);
    seedAgentRow(orchDir, { id: agentId, name: "reserved-agent", cwd: "/tmp", createdAt: Date.parse(old), kind: "session" });
    db.run(sql`INSERT INTO agent_endings(agent_id,ended_at,closed_by) VALUES (${agentId},${Date.parse(old)},NULL)`);
    db.run(sql`INSERT INTO agent_worktrees(agent_id,path,branch,base,provider) VALUES (${agentId},${"/tmp/worktree"},${"orch/expired"},${"main"},${"git"})`);
    db.run(sql`INSERT INTO agent_plexers(agent_id,plexer_id) VALUES (${agentId},${"headless"})`);
    acquireLease(orchDir, agentId, holder, Date.parse(old));

    expect(reapDeadAgentRecords(orchDir, 0, Date.now())).toEqual([agentId]);
    expect(row(db, sql`SELECT id FROM agents WHERE id=${agentId}`)).toBeUndefined();
    expect(row(db, sql`SELECT agent_id FROM agent_worktrees WHERE agent_id=${agentId}`)).toBeUndefined();
    expect(row(db, sql`SELECT agent_id FROM agent_plexers WHERE agent_id=${agentId}`)).toBeUndefined();
    expect(row(db, sql`SELECT id FROM agent_leases WHERE agent_id=${agentId}`)).toBeUndefined();
    expect(row(db, sql`SELECT id FROM agents WHERE name=${"reserved-agent"}`)).toBeUndefined();
    // The holder is a live agent in its own right and outlives what it held.
    expect(row(db, sql`SELECT id FROM agents WHERE id=${holder}`)).not.toBeUndefined();
  });

  // A gone agent's rows have no window: the liveness tick reaps them. The sweep
  // touches only its JSONL history, which ages under ended_agents_days.
  test("a dead parent goes in the same reap as its dead child", () => {
    const orchDir = fixture();
    seedAgent("deadparent", {}, orchDir);
    seedAgent("deadchild1", { spawnedBy: "deadparent" }, orchDir);
    expect(reapDeadAgentRecords(orchDir, 0, Date.now()).sort()).toEqual(["deadchild1", "deadparent"]);
    expect(row(orm(orchDir), sql`SELECT id FROM agents WHERE id='deadparent'`)).toBeUndefined();
  });

  test("a dead parent stays while a live child still points at it", () => {
    const orchDir = fixture();
    seedAgent("deadparent", {}, orchDir);
    seedAgent("livechild1", { spawnedBy: "deadparent" }, orchDir);
    seedLiveProcess(orchDir, "livechild1");
    expect(reapDeadAgentRecords(orchDir, 0, Date.now())).toEqual([]);
    expect(row(orm(orchDir), sql`SELECT id FROM agents WHERE id='deadparent'`)).not.toBeUndefined();
  });

  test("a dead agent a task still points at stays for a later reap", () => {
    const orchDir = fixture();
    seedQueueTask(orchDir, "queued", "queued", "2026-01-31T00:00:00.000Z");
    expect(reapDeadAgentRecords(orchDir, 0, Date.now())).toEqual([]);
    expect(row(orm(orchDir), sql`SELECT id FROM agents WHERE id='queue-agent'`)).not.toBeUndefined();
  });

  test("the sweep leaves a dead agent's rows alone and keeps its young history", () => {
    const orchDir = fixture();
    const key = "deadagent1";
    const dir = presenceDir(orchDir, key);
    seedStatus(orchDir, key, {});
    touchHistory(dir, NOW);
    expect(sweepExpiredRows(orchDir, settingsFixture({ ended_agents_days: 7 }), NOW, testLogger).ended_agents).toBe(0);
    expect(row(orm(orchDir), sql`SELECT id FROM agents WHERE id=${key}`)).not.toBeUndefined();
    expect(existsSync(dir)).toBe(true);
  });

  test("removes a gone agent's history once its last write is past the window", () => {
    const orchDir = fixture();
    const key = "deadagentm";
    const dir = presenceDir(orchDir, key);
    seedAgent(key, {}, orchDir);
    reapDeadAgentRecords(orchDir, 0, Date.now());
    touchHistory(dir, new Date(OLD));
    expect(sweepExpiredRows(orchDir, settingsFixture({ ended_agents_days: 7 }), NOW, testLogger).ended_agents).toBe(1);
    expect(existsSync(dir)).toBe(false);
  });

  test("keeps history whose newest file is inside the window", () => {
    const orchDir = fixture();
    const key = "deadagentn";
    const dir = presenceDir(orchDir, key);
    seedAgent(key, {}, orchDir);
    touchHistory(dir, new Date(OLD));
    writeFileSync(join(dir, "results.jsonl"), "{}\n");
    utimesSync(join(dir, "results.jsonl"), new Date(RECENT), new Date(RECENT));
    expect(sweepExpiredRows(orchDir, settingsFixture({ ended_agents_days: 7 }), NOW, testLogger).ended_agents).toBe(0);
    expect(existsSync(dir)).toBe(true);
  });

  test("a null window keeps history forever", () => {
    const orchDir = fixture();
    const key = "deadagentr";
    const dir = presenceDir(orchDir, key);
    seedAgent(key, {}, orchDir);
    touchHistory(dir, new Date("2020-01-01T00:00:00.000Z"));
    expect(sweepExpiredRows(orchDir, settingsFixture({ ended_agents_days: null }), NOW, testLogger).ended_agents).toBe(0);
    expect(existsSync(dir)).toBe(true);
  });

  test("never reaps a live agent or its history regardless of age", () => {
    const orchDir = fixture();
    const key = "liveagent1";
    const dir = presenceDir(orchDir, key);
    seedAgent(key, {}, orchDir);
    seedLiveProcess(orchDir, key);
    seedStatus(orchDir, key, {});
    ageAgent(orchDir, key, OLD);
    touchHistory(dir, new Date(OLD));
    expect(reapDeadAgentRecords(orchDir, 0, Date.now())).toEqual([]);
    expect(sweepExpiredRows(orchDir, settingsFixture({ ended_agents_days: 1 }), NOW, testLogger).ended_agents).toBe(0);
    expect(existsSync(dir)).toBe(true);
    expect(row(orm(orchDir), sql`SELECT id FROM agents WHERE id=${key}`)).not.toBeUndefined();
  });

  test("sweeps old logs but preserves logs for live agents", () => {
    const orchDir = fixture();
    const logs = join(orchDir, "logs");
    mkdirSync(logs);
    const deadLog = join(logs, "deadagent1.log");
    const liveLog = join(logs, "liveagent1.log");
    writeFileSync(deadLog, "dead");
    writeFileSync(liveLog, "live");
    seedAgent("liveagent1", {}, orchDir);
    seedLiveProcess(orchDir, "liveagent1");
    seedStatus(orchDir, "liveagent1", {});
    const old = new Date(NOW.getTime() - 8 * 24 * 60 * 60 * 1000);
    utimesSync(deadLog, old, old);
    utimesSync(liveLog, old, old);
    expect(sweepExpiredRows(orchDir, settingsFixture({ logs_days: 7 }), NOW, testLogger).logs).toBe(1);
    expect(existsSync(deadLog)).toBe(false);
    expect(existsSync(liveLog)).toBe(true);
  });

  test("does not sweep again one minute after the first tick", async () => {
    const orchDir = fixture();
    const controller = new AbortController();
    const originalNow = Date.now;
    const firstTick = NOW.getTime();
    let ticks = 0;
    try {
      Date.now = () => (ticks < 2 ? firstTick : firstTick + 60_000);
      const settings = settingsFixture({ runs_days: 1 });
      const baseSettings = inMemorySettingsManager(JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, ...settings }), settingsPath(orchDir));
      const settingsManager = {
        file: baseSettings.file,
        scope: { kind: "install" as const },
        current: () => {
          ticks += 1;
          if (ticks === 2) upsertRun(orchDir, run("inserted-after-sweep", "2020-01-01T00:00:00.000Z"));
          if (ticks === 3) controller.abort();
          return settings;
        },
        currentOrNull: () => settings,
        text: () => null,
        reload: () => settings,
        update: () => { throw new Error("settings update is not supported in this mock"); },
      };
      const loop = runWorkLoop({
    logger: testLogger,
        orchDir,
        wake: createWakeSignal(),
        tickMs: 1,
        continuous: true,
        signal: controller.signal,
        settings: settingsManager,
        settingsFor: settingsForProjects(settingsManager),
        models: testDaemonServices({ orchDir }).models,
      });
      await loop;
    } finally {
      Date.now = originalNow;
    }
    expect(selectRuns(orchDir)).toHaveLength(1);
  });

  test("prunes orch's own logs past the age cap", () => {
    const orchDir = fixture();
    const daemonLog = join(orchDir, "orch.log");
    writeFileSync(daemonLog, `${JSON.stringify({ proc: "orchd", pid: 1, at: 1, level: "info", event: "daemon.started" })}\n${JSON.stringify({ proc: "cli", pid: 2, at: 1, level: "info", event: "dispatch.cli-accepted" })}\n`);
    const old = new Date(NOW.getTime() - 8 * 24 * 60 * 60 * 1000);
    utimesSync(daemonLog, old, old);

    expect(sweepExpiredRows(orchDir, settingsFixture({ logs_days: 7 }), NOW, testLogger).logs).toBe(1);
    expect(existsSync(daemonLog)).toBe(false);
  });

  test("prunes orch's own logs past the size cap even when freshly written", () => {
    const orchDir = fixture();
    const daemonLog = join(orchDir, "orch.log");
    // A daemon resident for a month must not have a gigabyte log: the size cap is
    // the only thing that bounds a file whose mtime is refreshed on every record.
    writeFileSync(daemonLog, "x".repeat(ORCH_LOG_MAX_BYTES + 1));
    utimesSync(daemonLog, NOW, NOW);

    expect(sweepExpiredRows(orchDir, settingsFixture({ logs_days: 7 }), NOW, testLogger).logs).toBe(1);
    expect(existsSync(daemonLog)).toBe(false);
  });
});

const { logger: testLogger } = recordingLogger();

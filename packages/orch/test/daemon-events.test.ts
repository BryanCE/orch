import { afterEach, describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { selectRun, selectRuns, upsertRun } from "../src/store/run-rows.ts";
import { insertOutboxMessage, markOutboxDelivered } from "../src/store/outbox-rows.ts";
import { echoAwaited, expectEcho } from "../src/control/echo.ts";
import { orm } from "../src/store/connection.ts";
import { insertAgent, renameAgent, ensureHarness } from "../src/store/agent-rows.ts";
import { setSpace } from "../src/store/interval-rows.ts";
import { acceptPromptReport, acceptResultReport, acceptStatusReport, openLaunchRun, startLivenessTick } from "../src/daemon/server/status-report.ts";
import { askingEventFromRow, harnessEventFromReport, transitionEventFromRow } from "../src/daemon/server/status-events.ts";
import { eventState as agentStateOf } from "../src/notify/event.ts";
import { NOTIFY_EVENT } from "../src/protocol/notify.ts";
import { onMonitor, renderEventLine } from "../src/notify/monitor.ts";
import { AGENT_STATES } from "../src/agent-state.ts";
import { emitAndNotify, isRepeatTransition } from "../src/daemon/server/events.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { subscribeEvents } from "../src/daemon/client/rpc.ts";
import { eventLogId } from "../src/daemon/server/replay.ts";
import { selectAgentStatus } from "../src/store/status-rows.ts";
import { recordQuestion } from "../src/store/question-rows.ts";
import { flushPresenceHistory, presenceAgentDir } from "../src/presence/history.ts";
import { STATUS_LOG_FILE } from "../src/presence/schema.ts";
import { agentView } from "../src/store/agent-view.ts";
import { acquireLease } from "../src/store/lease-rows.ts";
import { statusRow } from "./helpers/presence.ts";
import { seedAgent as registerAgent, seedLiveProcess, seedOrch } from "./helpers/agent.ts";
import { removeTempDir, tempOrchDir as makeTempOrchDir } from "./helpers/tempdir.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { NotifyEntry } from "../src/settings/schema.ts";
import type { StatusPatch } from "../src/protocol/shapes/reports.ts";
import { sql } from "drizzle-orm";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { testServices } from "./helpers/services.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { isRecord } from "../src/util.ts";
import { askingEvent, eventBase, transitionEvent } from "./helpers/events.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { until } from "./helpers/until.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const directories: OrchDir[] = [];
const servers: RpcServer[] = [];
const noDirSettings = testServices({ orchDir: tempOrchDir(), settings: {} }).settings;

function tempOrchDir(): OrchDir {
  const directory = makeTempOrchDir("orch-events-");
  directories.push(directory);
  return directory;
}

/** Seed one agent through the normalized tables the composer reads. */
function seedAgent(orchDir: OrchDir, agentId: string, options: { harnessId?: string; space?: string } = {}): void {
  const harnessId = options.harnessId ?? "pi";
  ensureHarness(orchDir, harnessId, harnessId);
  insertAgent(orchDir, { host: TEST_HOST, id: agentId, spawnedBy: null, harnessId, cwd: orchDir, name: agentId, createdAt: 1 });
  seedLiveProcess(orchDir, agentId);
  if (options.space !== undefined) {
    orm(orchDir).run(sql`INSERT OR IGNORE INTO spaces (id, name, created_at) VALUES (${options.space}, ${options.space}, ${1})`);
    setSpace(orchDir, agentId, 1, options.space);
  }
}

function report(orchDir: OrchDir, key: string, patch: StatusPatch, publish: (event: NotifyEvent) => void): Promise<{ ok: true }> {
  return acceptStatusReport(TEST_HERE, orchDir, key, patch, publish, Date.now());
}


function eventState(value: unknown): string | undefined {
  if (typeof value !== "object" || value === null || !("newState" in value)) return undefined;
  const state = value.newState;
  return typeof state === "string" ? state : undefined;
}

function jsonValue(path: string): unknown {
  try {
    return JSON.parse(readFileSync(path, "utf8"));
  } catch {
    return undefined;
  }
}

function stringProperty(value: unknown, property: string): string | undefined {
  if (!isRecord(value)) return undefined;
  const result = value[property];
  return typeof result === "string" ? result : undefined;
}

afterEach(async () => {
  for (const server of servers.splice(0)) await server.close();
  for (const directory of directories.splice(0)) removeTempDir(directory);
});

describe("daemon presence events", () => {
  test("a report for an unregistered agent throws and publishes nothing", async () => {
    const orchDir = tempOrchDir();
    const events: NotifyEvent[] = [];
    const refused = await report(orchDir, mintAgentId(), { state: "working" }, (event) => events.push(event)).then(() => null, (error: unknown) => error);
    expect(refused).toBeInstanceOf(Error);
    expect(events).toEqual([]);
  });

  test("reports publish only changed-state transitions", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const events: NotifyEvent[] = [];
    await report(orchDir, key, { state: "working" }, (event) => events.push(event));
    expect(events).toHaveLength(0);
    await report(orchDir, key, { state: "idle" }, (event) => events.push(event));
    expect(events).toHaveLength(1);
    expect(events[0]).toMatchObject({ oldState: "working", newState: "idle" });
    await report(orchDir, key, { state: "idle" }, (event) => events.push(event));
    expect(events).toHaveLength(1);
  });

  test("an RPC subscriber receives a presence transition", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "working" }, () => { /* seed */ });
    const server = await startRpcServer(TEST_HERE, orchDir, stubRpcHandlers({
      "subscribe-events": () => ({ subscribed: true, place: { seq: 0, log: eventLogId(orchDir, Date.now(), TEST_BOOT.codeHash) } }),
    }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const received: unknown[] = [];
    const subscription = subscribeEvents(orchDir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, reconnectBaseMs: SETTINGS_DEFAULTS.daemon.reconnect_base_ms, reconnectCapMs: SETTINGS_DEFAULTS.daemon.reconnect_cap_ms, place: { seq: 0, log: eventLogId(orchDir, Date.now(), TEST_BOOT.codeHash) } }, (event) => received.push(event), (name) => process.env[name]);
    await report(orchDir, key, { state: "idle" }, (event) => server.emit(event));
    await until("the event", () => received.some((event) => eventState(event) === "idle"));
    subscription.close();
    expect(eventState(received[0])).toBe("idle");
  });

  test("a dispatched transition writes the full run row", async () => {
    const orchDir = tempOrchDir();
    const key = "runsfull01";
    const startedAtMs = Date.parse("2026-01-01T00:00:00.000Z");
    const finishedAtMs = Date.parse("2026-01-01T00:01:00.000Z");
    seedAgent(orchDir, key, { harnessId: "pi", space: "space-full" });
    const events: NotifyEvent[] = [];
    await report(orchDir, key, { state: "working", dispatchId: "dispatch-full", startedAt: startedAtMs }, (event) => events.push(event));
    await report(orchDir, key, {
      state: "done",
      dispatchId: "dispatch-full",
      task: "the complete task",
      model: { provider: "provider", id: "model-full" },
      startedAt: startedAtMs,
      finishedAt: finishedAtMs,
      tokens: { input: 11, output: 22, cacheRead: 33, cacheWrite: 44 },
      cost: 1.25,
      turns: 7,
      lastError: "last problem",
    }, (event) => events.push(event));
    const run = selectRun(orchDir, "dispatch-full");
    expect(run).toMatchObject({
      dispatchId: "dispatch-full",
      agentKey: key,
      adapter: "pi",
      model: "model-full",
      task: "the complete task",
      state: "done",
      startedAt: startedAtMs,
      finishedAt: finishedAtMs,
      tokensIn: 11,
      tokensOut: 22,
      cacheRead: 33,
      cacheWrite: 44,
      cost: 1.25,
      turns: 7,
      lastError: "last problem",
    });
    expect(run?.space).toBeUndefined();
    expect(events.some((event) => eventState(event) === "done")).toBe(true);
  });

  test("a result report stores the complete result text", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const resultText = "x".repeat(3_000);
    const finishedAt = Date.parse("2026-01-01T00:01:00.000Z");
    acceptResultReport(orchDir, key, { text: resultText, dispatchId: "dispatch-result", finishedAt }, Date.now());
    expect(selectRun(orchDir, "dispatch-result")?.result).toBe(resultText);
  });

  test("a prompt taken at launch settles a run its reports never name", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    openLaunchRun(TEST_HERE, orchDir, key, "reply ok", Date.now());
    const dispatchId = selectAgentStatus(orchDir, key)?.dispatchId;
    expect(dispatchId).toBeString();
    await report(orchDir, key, { state: "working", task: "reply ok", startedAt: 3 }, () => { /* working */ });
    await report(orchDir, key, { state: "done", finishedAt: 4 }, () => { /* done */ });
    acceptResultReport(orchDir, key, { text: "ok", finishedAt: 4 }, Date.now());
    expect(selectRun(orchDir, dispatchId ?? "")).toMatchObject({ agentKey: key, state: "done", task: "reply ok", result: "ok" });
  });

  test("a prompt no delivery carried starts the launch run still waiting", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key, { harnessId: "claude" });
    openLaunchRun(TEST_HERE, orchDir, key, "reply ok", Date.now());
    const dispatchId = selectAgentStatus(orchDir, key)?.dispatchId;
    expect(dispatchId).toBeString();
    await acceptPromptReport(TEST_HERE, orchDir, key, "reply ok", null, () => { /* working */ }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId, task: "reply ok" });
    acceptResultReport(orchDir, key, { text: "ok", finishedAt: 5 }, Date.now());
    expect(selectRun(orchDir, dispatchId ?? "")?.result).toBe("ok");
  });

  test("a result that names no model or usage keeps what the working run recorded", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key, { harnessId: "claude" });
    const tokens = { input: 10, output: 20, cacheRead: 30, cacheWrite: 40 };
    await report(orchDir, key, { state: "working", dispatchId: "d-claude", startedAt: 2, task: "review", model: { provider: "anthropic", id: "claude-opus-5-5" } }, () => { /* working */ });
    await report(orchDir, key, { state: "done", finishedAt: 7, tokens, turns: 3 }, () => { /* done */ });
    acceptResultReport(orchDir, key, { text: "answer", finishedAt: 7 }, Date.now());
    expect(selectRun(orchDir, "d-claude")).toMatchObject({
      state: "done",
      adapter: "claude",
      model: "claude-opus-5-5",
      task: "review",
      startedAt: 2,
      finishedAt: 7,
      tokensIn: 10,
      tokensOut: 20,
      cacheRead: 30,
      cacheWrite: 40,
      turns: 3,
      result: "answer",
    });
  });

  test("a result's own usage replaces the working run's", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key, { harnessId: "claude" });
    await report(orchDir, key, { state: "working", dispatchId: "d-usage", startedAt: 2, tokens: { input: 1, output: 1, cacheRead: 1, cacheWrite: 1 } }, () => { /* working */ });
    acceptResultReport(orchDir, key, { text: "answer", finishedAt: 9, tokens: { input: 5, output: 6, cacheRead: 7, cacheWrite: 8 }, turns: 2 }, Date.now());
    expect(selectRun(orchDir, "d-usage")).toMatchObject({ adapter: "claude", tokensIn: 5, tokensOut: 6, cacheRead: 7, cacheWrite: 8, turns: 2 });
  });

  test("a status report after the result leaves the settled run alone", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "working", dispatchId: "d1", startedAt: 1 }, () => { /* seed */ });
    acceptResultReport(orchDir, key, {
      text: "answer",
      dispatchId: "d1",
      finishedAt: 5,
      cost: 0.5,
    }, Date.now());
    await report(orchDir, key, {
      state: "idle",
      dispatchId: "d1",
      finishedAt: null,
      cost: 0,
      tokens: null,
    }, () => { /* settled */ });
    expect(selectRun(orchDir, "d1")).toMatchObject({
      state: "done",
      result: "answer",
      finishedAt: 5,
      cost: 0.5,
    });
  });

  test.each(["unknown", "wrong target", "wrong action", "foreign run"])("a prompt report refuses a delivery with %s without changing status", async (kind) => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    const other = mintAgentId();
    seedAgent(orchDir, key);
    seedAgent(orchDir, other);
    await report(orchDir, key, { state: "idle" }, () => { /* seed */ });
    if (kind !== "unknown") {
      insertOutboxMessage(orchDir, { createdAt: Date.now(),
        id: "d-invalid", target: kind === "wrong target" ? other : key,
        payload: kind === "wrong action"
          ? { action: "message", from: key, sender: key, text: "work" }
          : { action: "dispatch", text: "work" },
      });
    }
    if (kind === "foreign run") upsertRun(orchDir, { dispatchId: "d-invalid", agentKey: other, state: "working", startedAt: 1 });
    const before = selectAgentStatus(orchDir, key);
    const events: NotifyEvent[] = [];
    expect(() => acceptPromptReport(TEST_HERE, orchDir, key, "work", { id: "d-invalid", action: "dispatch" }, (event) => { events.push(event); }, Date.now())).toThrow(`delivery d-invalid is not a dispatch for ${key}`);
    expect(selectAgentStatus(orchDir, key)).toEqual(before);
    expect(events).toEqual([]);
    expect(selectRun(orchDir, "d-invalid")?.agentKey).toBe(kind === "foreign run" ? other : undefined);
  });

  test("a prompt report binds the run to the dispatch that carried it", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "idle" }, () => { /* start */ });
    const events: NotifyEvent[] = [];
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "d-carried", target: key, payload: { action: "dispatch", text: "do   the\ntask" } });
    markOutboxDelivered(orchDir, "d-carried");
    await acceptPromptReport(TEST_HERE, orchDir, key, "do   the\ntask", { id: "d-carried", action: "dispatch" }, (event) => { events.push(event); }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-carried", task: "do   the\ntask" });
    expect(events.map(eventState)).toEqual(["working"]);
  });

  test("a prompt report with no delivery binds the dispatch orchd typed, by its echo, and acks it", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "idle" }, () => { /* start */ });
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "d-typed", target: key, payload: { action: "dispatch", text: "typed task" } });
    markOutboxDelivered(orchDir, "d-typed");
    expectEcho(key, { id: "d-typed", kind: "run", text: "typed task" });
    await acceptPromptReport(TEST_HERE, orchDir, key, "typed task", null, () => { /* working */ }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-typed", task: "typed task" });
    expect(echoAwaited("d-typed")).toBe(false);
  });

  test("a message or an answer keeps the run it lands in", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "asking", dispatchId: "d-run", task: "work", startedAt: 1 }, () => { /* seed */ });
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "d-message", target: key, payload: { action: "message", from: key, sender: key, text: "also do this" } });
    await acceptPromptReport(TEST_HERE, orchDir, key, "also do this", { id: "d-message", action: "message" }, () => { /* message */ }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-run", task: "work" });
    await acceptPromptReport(TEST_HERE, orchDir, key, "yes", { id: "d-answer", action: "answer" }, () => { /* answer */ }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-run", task: "work" });
  });

  test("an answer orchd typed keeps the run it lands in, so the run still ends", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "asking", dispatchId: "d-round", task: "review", startedAt: 1 }, () => { /* seed */ });
    expectEcho(key, { id: "d-typed-answer", kind: "answer", text: "The user has not ruled on this." });
    await acceptPromptReport(TEST_HERE, orchDir, key, "The user has not ruled on this.", null, () => { /* answer */ }, Date.now());
    expect(echoAwaited("d-typed-answer")).toBe(false);
    await report(orchDir, key, { state: "done", finishedAt: 9 }, () => { /* done */ });
    expect(selectRun(orchDir, "d-round")).toMatchObject({ state: "done", task: "review", finishedAt: 9 });
  });

  test("a prompt no delivery carried into a run still open keeps that run", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "asking", dispatchId: "d-open", task: "review", startedAt: 1 }, () => { /* seed */ });
    await acceptPromptReport(TEST_HERE, orchDir, key, "typed by the human", null, () => { /* working */ }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-open", task: "review" });
  });

  test("a result report with no dispatch id settles the run its status row holds", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    insertOutboxMessage(orchDir, { createdAt: Date.now(), id: "d-bound", target: key, payload: { action: "dispatch", text: "work" } });
    await acceptPromptReport(TEST_HERE, orchDir, key, "work", { id: "d-bound", action: "dispatch" }, () => { /* start */ }, Date.now());
    await report(orchDir, key, { state: "done", finishedAt: 9 }, () => { /* done */ });
    acceptResultReport(orchDir, key, { text: "the answer", finishedAt: 9 }, Date.now());
    expect(selectRun(orchDir, "d-bound")).toMatchObject({ state: "done", result: "the answer" });
  });

  test("a prompt no delivery carried opens a run that is no dispatch of orch's, once the last run started", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "done", dispatchId: "d-old", startedAt: 1, finishedAt: 2 }, () => { /* seed */ });
    await acceptPromptReport(TEST_HERE, orchDir, key, "typed by the human", null, () => { /* start */ }, Date.now());
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: null });
  });

  test("repeated transitions upsert one run and only terminal states set finishedAt", async () => {
    const orchDir = tempOrchDir();
    const key = "runsrepeat";
    const startedAt = Date.parse("2026-01-02T00:00:00.000Z");
    const events: NotifyEvent[] = [];
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "working", dispatchId: "dispatch-repeat", startedAt, task: "first task" }, (event) => events.push(event));
    await report(orchDir, key, {
      state: "blocked", dispatchId: "dispatch-repeat", startedAt, task: "updated task",
      tokens: { input: 4, output: 5, cacheRead: 0, cacheWrite: 0 }, cost: 0.5, turns: 2,
    }, (event) => events.push(event));
    const blockedRun = selectRuns(orchDir)[0];
    expect(blockedRun).toMatchObject({ state: "blocked", startedAt, task: "updated task", tokensIn: 4, turns: 2 });
    expect(blockedRun?.finishedAt).toBeUndefined();

    await report(orchDir, key, { state: "done", dispatchId: "dispatch-repeat", startedAt, finishedAt: Date.parse("2026-01-02T00:02:00.000Z") }, (event) => events.push(event));
    const runs = selectRuns(orchDir);
    expect(runs).toHaveLength(1);
    expect(runs[0]).toMatchObject({ dispatchId: "dispatch-repeat", state: "done", startedAt, finishedAt: Date.parse("2026-01-02T00:02:00.000Z") });
  });

  test("a status without a dispatch id does not write history", async () => {
    const orchDir = tempOrchDir();
    const key = "runshuman1";
    const events: NotifyEvent[] = [];
    seedAgent(orchDir, key);
    await report(orchDir, key, { state: "working" }, (event) => events.push(event));
    await report(orchDir, key, { state: "done", finishedAt: Date.parse("2026-01-03T00:00:00.000Z") }, (event) => events.push(event));
    expect(selectRuns(orchDir)).toEqual([]);
  });

  test("a throwing history write does not stop event delivery", async () => {
    const orchDir = tempOrchDir();
    const key = "runsbroken";
    seedAgent(orchDir, key);
    orm(orchDir).run(sql.raw("CREATE TRIGGER fail_run_history BEFORE INSERT ON runs BEGIN SELECT RAISE(ABORT, 'history disabled'); END;"));
    const events: NotifyEvent[] = [];
    await report(orchDir, key, { state: "working", dispatchId: "dispatch-broken", startedAt: Date.parse("2026-01-04T00:00:00.000Z") }, (event) => events.push(event));
    await report(orchDir, key, { state: "done", dispatchId: "dispatch-broken", finishedAt: Date.parse("2026-01-04T00:01:00.000Z") }, (event) => events.push(event));
    expect(events.some((event) => eventState(event) === "done")).toBe(true);
  });

  test("a flapping status file cannot storm the stream with repeat transitions", () => {
    const flap = transitionEvent({ ...eventBase, key: "w9:flap", oldState: "aborted", newState: "done" });
    const emitted: unknown[] = [];
    emitAndNotify((event) => emitted.push(event), [], { ...flap }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    emitAndNotify((event) => emitted.push(event), [], { ...flap }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    emitAndNotify((event) => emitted.push(event), [], { ...flap, oldState: "done", newState: "aborted" }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    emitAndNotify((event) => emitted.push(event), [], { ...flap, oldState: "done", newState: "aborted" }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    expect(emitted.length).toBe(2);
  });

  test("a genuine repeat of the same transition for new work still publishes", () => {
    const done = transitionEvent({ ...eventBase, key: "w9:redo", oldState: "working", newState: "done" });
    const emitted: unknown[] = [];
    emitAndNotify((event) => emitted.push(event), [], { ...done, task: "first dispatch", dispatchId: "d1" }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    emitAndNotify((event) => emitted.push(event), [], { ...done, task: "second dispatch", dispatchId: "d2" }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    expect(emitted.length).toBe(2);
  });

  test("the same transition twice in a row is a repeat, however far apart", () => {
    const event = transitionEvent({ ...eventBase, key: "w9:twice", oldState: "working", newState: "done" });
    expect(isRepeatTransition(event)).toBe(false);
    expect(isRepeatTransition(event)).toBe(true);
    expect(isRepeatTransition(event)).toBe(true);
  });

  test("a second turn of one run ends on a done that is published", () => {
    const done = transitionEvent({ ...eventBase, key: "w9:second-turn", oldState: "working", newState: "done", dispatchId: "d1", task: "the task" });
    const emitted: unknown[] = [];
    emitAndNotify((value) => emitted.push(value), [], done, undefined, noDirSettings, undefined, (name) => process.env[name]);
    emitAndNotify((value) => emitted.push(value), [], { ...done, oldState: "done", newState: "working" }, undefined, noDirSettings, undefined, (name) => process.env[name]);
    emitAndNotify((value) => emitted.push(value), [], done, undefined, noDirSettings, undefined, (name) => process.env[name]);
    expect(emitted).toHaveLength(3);
  });

  test("presence transitions resolve the human name before emission", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const row = statusRow({ agentId: key, state: "error", dispatchId: "dispatch-name", task: "the task", lastError: "because" });
    const now = new Date("2026-02-03T04:05:06.000Z");
    const event = transitionEventFromRow(orchDir, row, "working", "error", now);
    expect(event).toMatchObject({ agent: key, dispatchId: "dispatch-name", task: "the task", reason: "because" });
    expect(event).not.toHaveProperty("holder");

    seedOrch(orchDir, "holder-orch", "pi", now.getTime());
    acquireLease(orchDir, key, "holder-orch", now.getTime());
    const heldEvent = transitionEventFromRow(orchDir, row, "working", "error", now);
    expect(heldEvent.holder).toBe("holder-orch");
  });

  test("presence transitions use the normalized agent name after rename", () => {
    const orchDir = tempOrchDir();
    const key = "agentrenam";
    ensureHarness(orchDir, "pi", "Pi");
    insertAgent(orchDir, { host: TEST_HOST, id: key, spawnedBy: null, harnessId: "pi", cwd: orchDir, name: "Before", createdAt: 1 });
    seedLiveProcess(orchDir, key);
    expect(renameAgent(orchDir, key, "After")).toBe(true);
    const row = statusRow({ agentId: key, state: "done" });
    const event = transitionEventFromRow(orchDir, row, "working", "done", new Date());
    expect(event.name).toBe("After");
  });

  test("status rows preserve the complete asking transition payload", () => {
    const orchDir = tempOrchDir();
    const key = "askpayload";
    ensureHarness(orchDir, "pi", "Pi");
    insertAgent(orchDir, { host: TEST_HOST, id: key, spawnedBy: null, harnessId: "pi", cwd: orchDir, name: "Ada's worker", createdAt: 1 });
    seedLiveProcess(orchDir, key);
    const now = new Date("2026-02-03T04:05:06.000Z");
    const row = statusRow({
      agentId: key,
      state: "asking",
      dispatchId: "dispatch-asking",
      modelProvider: "provider",
      modelId: "model-a",
      thinking: "deep",
      task: "real task",
      blockedMessage: "Need input",
      cost: 1.5,
      lastError: "ignored for asking",
      lastText: "latest answer",
      contextPercent: 42,
      tokensIn: 1,
      tokensOut: 2,
      cacheRead: 3,
      cacheWrite: 4,
      filesTouched: JSON.stringify(["a.ts", "b.ts"]),
    });
    const event = askingEventFromRow(orchDir, row, "working", 1, false, now);
    expect(event).toMatchObject(askingEvent({
      key,
      agent: "Ada's worker",
      name: "Ada's worker",
      dispatchId: "dispatch-asking",
      model: "model-a:deep",
      oldState: "working",
      newState: "asking",
      askCount: 1,
      gaveUp: false,
      ts: now.toISOString(),
      lastError: "ignored for asking",
      lastText: "latest answer",
      ctxPercent: 42,
      tokens: { input: 1, output: 2, cacheRead: 3, cacheWrite: 4 },
      filesTouched: ["a.ts", "b.ts"],
    }));
    expect(event.type).toBe("asking");
  });

  test("transition events use blocked messages while asking events use pending questions", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    recordQuestion(orchDir, { id: "question-event", agentId: key, question: "What should I do?", askedAt: 1, options: [], supersede: true });
    const row = statusRow({ agentId: key, state: "blocked", task: "continue work", blockedMessage: "waiting on disk" });

    const blocked = transitionEventFromRow(orchDir, row, "working", "blocked", new Date());
    expect(blocked.reason).toBe("waiting on disk");
    expect(blocked.task).not.toStartWith("Q:");

    const asking = askingEventFromRow(orchDir, row, "working", 1, false, new Date());
    expect(asking.task).toStartWith("Q: ");
    expect(asking.reason).toBe("What should I do?");
  });

  test("an asking report publishes an asking event", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const events: NotifyEvent[] = [];
    await report(orchDir, key, { state: "working" }, (event) => events.push(event));
    await report(orchDir, key, { state: "asking", blockedMessage: "Need input" }, (event) => events.push(event));
    expect(events).toHaveLength(1);
    expect(events[0]).toMatchObject({ type: "asking", newState: "asking", askCount: 1, gaveUp: false, reason: "Need input" });
    expect(events[0]?.type === "asking" ? events[0].task : undefined).toStartWith("Q: ");
  });

  test("an asking transition drives command sink delivery", async () => {
    const orchDir = tempOrchDir();
    const output = join(orchDir, "notification.json");
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const sink: NotifyEntry = {
      id: "command",
      on: ["asking"],
      command: [process.execPath, "-e", `const fs = require("node:fs"); fs.writeFileSync(${JSON.stringify(output)}, fs.readFileSync(0, "utf8"));`],
    };
    const settings = testServices({ orchDir, settings: {} }).settings;
    const publish = (event: NotifyEvent): void => emitAndNotify(() => { /* noop */ }, [sink], event, orchDir, settings, undefined, (name) => process.env[name]);
    await report(orchDir, key, { state: "working" }, publish);
    await report(orchDir, key, { state: "asking", blockedMessage: "Need input" }, publish);
    await until("the event", () => stringProperty(jsonValue(output), "newState") === "asking");
    expect(stringProperty(jsonValue(output), "title")).toStartWith("ASKING");
  });

  test("liveness re-arms after a failed pass and logs the failure", async () => {
    const { logger, records } = recordingLogger();
    let attempts = 0;
    const tick = startLivenessTick(TEST_HERE, tempOrchDir(), () => 2, () => undefined, logger, () => {
      attempts += 1;
      if (attempts === 1) throw new Error("reap failed");
      return 0;
    }, Date.now);
    await until("the next liveness pass", () => records.some((record) => record.event === "tick.liveness"));
    tick.stop();
    expect(attempts).toBeGreaterThanOrEqual(2);
    expect(records.some((record) => record.event === "tick.liveness.failed" && record.fields?.error === "reap failed")).toBe(true);
  });

  test("liveness announces a dead process as exited, then reaps its rows", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    registerAgent(key, { name: key }, orchDir);
    const events: NotifyEvent[] = [];
    const { logger, records } = recordingLogger();
    await report(orchDir, key, { state: "working" }, (event) => events.push(event));
    const tick = startLivenessTick(TEST_HERE, orchDir, () => 10, (event) => events.push(event), logger, () => 0, Date.now);
    await until("the event", () => events.some((event) => eventState(event) === "exited"));
    tick.stop();
    expect(events.some((event) => eventState(event) === "exited")).toBe(true);
    // Dead means gone: no row of any kind is left for it.
    expect(selectAgentStatus(orchDir, key)).toBeUndefined();
    expect(agentView(orchDir, key)).toBeNull();
    expect(records.some((record) => record.event === "tick.liveness" && typeof record.fields?.elapsedMs === "number")).toBe(true);
  });
});

describe("status history", () => {
  test("only a state change appends a line, holding what moved and the open question", async () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const publish = (): void => undefined;
    await report(orchDir, key, { state: "working", task: "build it", dispatchId: "d1" }, publish);
    await report(orchDir, key, { state: "working", task: "build it", dispatchId: "d1", lastText: "halfway" }, publish);
    await report(orchDir, key, { state: "working", task: "build it", dispatchId: "d1", lastText: "halfway" }, publish);
    recordQuestion(orchDir, { id: "q1", agentId: key, question: "Which file?", askedAt: 2, options: [], supersede: true });
    await report(orchDir, key, { state: "asking", task: "build it", dispatchId: "d1", lastText: "halfway" }, publish);
    await report(orchDir, key, { state: "done", task: "build it", dispatchId: "d1", lastText: "finished" }, publish);
    flushPresenceHistory();

    const lines = readFileSync(join(presenceAgentDir(key, orchDir), STATUS_LOG_FILE), "utf8").trim().split("\n")
      .map((line): unknown => JSON.parse(line));
    expect(lines).toHaveLength(3);
    expect(lines[0]).toMatchObject({ state: "working", task: "build it", dispatchId: "d1" });
    expect(lines[1]).toMatchObject({ state: "asking", lastText: "halfway", question: "Which file?" });
    expect(lines[2]).toMatchObject({ state: "done", lastText: "finished" });
    for (const line of lines.slice(1)) {
      expect(line).not.toHaveProperty("task");
      expect(line).not.toHaveProperty("dispatchId");
    }
  });
});

describe("harness events", () => {
  test("a reported event is published about its agent, with its time and a summary cut at the setting", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key, { space: "w1" });
    const event = harnessEventFromReport(orchDir, key, { event: "tool.call", at: 1_700_000_000_000, summary: "tool=Bash command=bun\n  check and more" }, 24);
    expect(event).toMatchObject({ type: "harness", newState: "harness", key, agent: key, space: "w1", host: TEST_HOST, event: "tool.call", summary: "tool=Bash command=bun...", ts: "2023-11-14T22:13:20.000Z" });
    expect(NOTIFY_EVENT.safeParse(event).success).toBe(true);
    expect(renderEventLine(event, null, 400)).toBe(`HARNESS ${key}: tool.call tool=Bash command=bun...`);
  });

  test("an event about an agent the store does not hold is refused", () => {
    const orchDir = tempOrchDir();
    expect(() => harnessEventFromReport(orchDir, "missing", { event: "tool.call", at: 1, summary: "" }, 24)).toThrow("agent missing does not exist");
  });

  test("a harness event never repeats, reaches no monitor, and notifies for no state", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    const event = harnessEventFromReport(orchDir, key, { event: "tool.call", at: 1, summary: "tool=Read" }, 24);
    expect(isRepeatTransition(event)).toBe(false);
    expect(isRepeatTransition(event)).toBe(false);
    expect(onMonitor(AGENT_STATES)(event)).toBe(false);
    expect(agentStateOf(event)).toBeUndefined();
  });
});

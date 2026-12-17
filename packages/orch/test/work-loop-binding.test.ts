import { recordingLogger } from "./helpers/logger.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { runWorkLoop, statusSpeaksForTask } from "../src/daemon/server/work-loop.ts";
import { createWakeSignal } from "../src/daemon/server/wake.ts";
import { addTask, listTasks, type TaskRec } from "../src/queue.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { seedStatus } from "./helpers/presence.ts";
import { seedAgentRow, seedLiveProcess } from "./helpers/agent.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import { sql } from "drizzle-orm";
import { testDaemonServices } from "./helpers/services.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE } from "./helpers/host.ts";
function claimedTask(): TaskRec {
  return {
    id: "t1", text: "x", opts: {}, enqueuedBy: "orch", scopeAgentId: null,
    scopePackId: "orch", scopeSpaceId: null, createdAt: "", updatedAt: "",
    state: "claimed", attempts: [{ since: 1, until: null, agentId: "worker0001", dispatchId: "mine", outcome: null, result: null, error: null }],
  };
}

describe("work loop attempt binding", () => {
  test("statusSpeaksForTask verifies the current attempt dispatch id", () => {
    const task = claimedTask();
    expect(statusSpeaksForTask(null, task)).toBe(false);
    expect(statusSpeaksForTask({}, task)).toBe(true);
    expect(statusSpeaksForTask({ dispatchId: "mine" }, task)).toBe(true);
    expect(statusSpeaksForTask({ dispatchId: "other" }, task)).toBe(false);
  });

  test("a status reported before the attempt began speaks for no task", () => {
    const task = claimedTask();
    expect(statusSpeaksForTask({ updatedAt: 0 }, task)).toBe(false);
    expect(statusSpeaksForTask({ updatedAt: 1 }, task)).toBe(true);
  });
});

const directories: OrchDir[] = [];
afterEach(() => { closeAllStores(); while (directories.length) removeTempDir(directories.pop()!); });

/** A1: the presence key IS the minted id the runner's attempts and events carry
 *  — the plexer and the space are environment, never segments of an address. */
const RUNNER_KEY = "runner0000";

/** An enqueuer and one runner in its pack, with the runner idle on disk. */
function fleet(): OrchDir {
  const dir = tempOrchDir("orch-work-loop-enqueuer-");
  directories.push(dir);
  const db = orm(dir);
  db.run(sql`INSERT INTO harnesses(id,name) VALUES ('pi','Pi')`);
  seedAgentRow(dir, { id: "enq", cwd: "/repo", createdAt: 1, kind: "session" });
  seedAgentRow(dir, { id: "runner0000", spawnedBy: "enq", name: "runner", cwd: "/repo", createdAt: 1 });
  seedLiveProcess(dir, "runner0000");
  seedStatus(dir, RUNNER_KEY, { state: "idle", label: "Runner" });
  writeSettingsFixture(dir);
  return dir;
}

describe("Cq4: results go to the enqueuer, not the runner", () => {
  test("continuous work passes record tick timing", async () => {
    const dir = fleet();
    const controller = new AbortController();
    const wake = createWakeSignal();
    let waited = false;
    const controlledWake = {
      wake: (): void => wake.wake(),
      next: (timeoutMs: number, signal?: AbortSignal): Promise<void> => {
        if (!waited) {
          waited = true;
          controller.abort();
        }
        return wake.next(timeoutMs, signal);
      },
    };
    const { logger, records } = recordingLogger();
    const services = testDaemonServices({ orchDir: dir, settings: {} });
    await runWorkLoop(TEST_HERE, {
      now: Date.now,
      logger,
      orchDir: dir,
      wake: controlledWake,
      tickMs: () => 1_000,
      signal: controller.signal,
      continuous: true,
      json: true,
      settings: services.settings,
      settingsFor: services.settingsFor,
      deliver: () => Promise.resolve("queued"),
    }, services.machine.getenv);
    const ticks = records.filter((record) => record.event === "tick.work");
    expect(ticks).toHaveLength(1);
    expect(typeof ticks[0]?.fields?.elapsedMs).toBe("number");
  });

  test("every task event the work loop publishes is keyed to whoever enqueued it", async () => {
    const dir = fleet();
    const previous = process.env.ORCH_DIR;
    process.env.ORCH_DIR = dir;
    const published: NotifyEvent[] = [];
    try {
      const task = addTask(dir, Date.now(), "cross-pack result", {}, "enq");
      await runWorkLoop(TEST_HERE, {
    now: Date.now,
    logger: testLogger,
        orchDir: dir,
        wake: createWakeSignal(),
        tickMs: () => 10,
        once: true,
        json: true,
        settings: testDaemonServices({ orchDir: dir, settings: {} }).settings,
        settingsFor: testDaemonServices({ orchDir: dir, settings: {} }).settingsFor,
        deliver: () => Promise.resolve("queued"),
        dispatch: () => {
          seedStatus(dir, RUNNER_KEY, { state: "done", label: "Runner" });
          return Promise.resolve();
        },
        onEvent: (event) => published.push(event),
      }, (name) => process.env[name]);
      expect(published.map((event) => event.type === "task" ? event.newState : undefined)).toEqual(["claimed", "done"]);
      // The runner ran it; the enqueuer is who hears about it.
      expect(published.map((event) => event.key)).toEqual(["enq", "enq"]);
      expect(published.map((event) => event.type === "task" ? event.task : undefined)).toEqual([task.text, task.text]);
    } finally {
      if (previous === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = previous;
    }
  }, 20_000);
});

const { logger: testLogger } = recordingLogger();

describe("a pushed task stays with its agent", () => {
  test("an agent holding a claimed task gets no second task before it reports", async () => {
    const dir = fleet();
    const services = testDaemonServices({ orchDir: dir, settings: {} });
    const first = addTask(dir, Date.now(), "first", {}, "enq");
    const second = addTask(dir, Date.now(), "second", {}, "enq");
    const pass = () => runWorkLoop(TEST_HERE, {
      now: Date.now,
      logger: testLogger, orchDir: dir, wake: createWakeSignal(), tickMs: () => 10, once: true, json: true,
      settings: services.settings, settingsFor: services.settingsFor, deliver: () => Promise.resolve("queued"),
      // The agent has not reported yet: it still reads idle.
      dispatch: () => Promise.resolve(),
    }, services.machine.getenv);
    await pass();
    await pass();
    const states = new Map(listTasks(dir).map((task) => [task.id, task.state]));
    expect(states.get(first.id)).toBe("claimed");
    expect(states.get(second.id)).toBe("queued");
  }, 20_000);
  test("a task's prompt goes to its agent's outbox under the claimed attempt's dispatch id", async () => {
    const dir = fleet();
    const services = testDaemonServices({ orchDir: dir, settings: {} });
    const task = addTask(dir, Date.now(), "the work", {}, "enq");
    const delivered: { key: string; text: string; id: string }[] = [];
    await runWorkLoop(TEST_HERE, {
      now: Date.now,
      logger: testLogger, orchDir: dir, wake: createWakeSignal(), tickMs: () => 10, once: true, json: true,
      settings: services.settings, settingsFor: services.settingsFor,
      deliver: (key, text, id) => { delivered.push({ key, text, id }); return Promise.resolve("queued"); },
    }, services.machine.getenv);
    const claimed = listTasks(dir).find((row) => row.id === task.id);
    expect(claimed?.state).toBe("claimed");
    expect(delivered).toHaveLength(1);
    expect(delivered[0]?.key).toBe(RUNNER_KEY);
    expect(delivered[0]?.text).toContain("the work");
    expect(delivered[0]?.id).toBe(claimed?.attempts.at(-1)?.dispatchId);
  }, 20_000);
});

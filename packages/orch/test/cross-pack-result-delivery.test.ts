import type { OrchDir } from "../src/types/core.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { queueMessage } from "../src/daemon/server/mail.ts";
import { message } from "../src/daemon/server/handlers/write.ts";
import { deliverTaskResult } from "../src/daemon/server/result-delivery.ts";
import { MESSAGE_ROW } from "../src/protocol/bridge.ts";
import { RPC_PARAMS } from "../src/protocol/methods.ts";
import { setSpace } from "../src/store/interval-rows.ts";
import { insertAgent } from "../src/store/agent-rows.ts";
import { enqueueTask, insertAttempt, settleAttempt, taskState } from "../src/store/task-rows.ts";
import { selectPendingOutbox, selectOutboxMessage } from "../src/store/outbox-rows.ts";
import { rejection } from "./helpers/rejection.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { sql } from "drizzle-orm";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { testServices } from "./helpers/services.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";

function settingsFor(directory: OrchDir) {
  return testServices({ orchDir: directory, settings: { fleet: { cross_space: false } } }).settings.current();
}

/**
 * Results and peer messages are mail: an outbox row pushed down the recipient's
 * bridge link. A wall refusal is best-effort for settled task results.
 */

const dirs: OrchDir[] = [];
const savedOrchDir: OrchDir | undefined = process.env.ORCH_DIR === undefined ? undefined : orchDirAt(process.env.ORCH_DIR);
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop()!);
  if (savedOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = savedOrchDir;
});

/** The daemon a test sends messages from, with cross-space writes off as the fixture sets them. */
function stateFor(directory: OrchDir) {
  return idleDaemonState(testServices({ orchDir: directory, settings: { fleet: { cross_space: false } } }), directory);
}

function fixture(): OrchDir {
  const directory = tempOrchDir("orch-cross-pack-result-");
  dirs.push(directory);
  process.env.ORCH_DIR = directory;
  writeSettingsFixture(directory, { fleet: { cross_space: false } });
  orm(directory).run(sql`INSERT INTO harnesses(id,name) VALUES (${"pi"},${"Pi"})`);
  orm(directory).run(sql`INSERT INTO spaces(id,name,created_at) VALUES (${"ask-space"},${"Ask space"},1),(${"run-space"},${"Run space"},1)`);
  insertAgent(directory, { host: TEST_HOST, id: "asker", spawnedBy: null, harnessId: "pi", cwd: "/repo", name: "asker", createdAt: 1 });
  insertAgent(directory, { host: TEST_HOST, id: "otherorch", spawnedBy: null, harnessId: "pi", cwd: "/repo", name: "otherorch", createdAt: 2 });
  insertAgent(directory, { host: TEST_HOST, id: "runner", spawnedBy: "otherorch", harnessId: "pi", cwd: "/repo", name: "runner", createdAt: 3 });
  return directory;
}

function mailRow(directory: OrchDir, target: string) {
  return selectPendingOutbox(directory, Number.MAX_SAFE_INTEGER).find((row) => row.target === target);
}

function settledTask(directory: OrchDir, outcome: "done" | "failed" = "done"): void {
  enqueueTask(directory, { id: "t1", text: "survey the repo", opts: {}, enqueuedBy: "asker", scopeAgentId: "runner", createdAt: 5 });
  insertAttempt(directory, "t1", "runner", "d1", 6);
  if (outcome === "done") settleAttempt(directory, "t1", 6, 7, "done", { result: { findings: 3 } });
  else settleAttempt(directory, "t1", 6, 7, "failed", { error: "the tool blew up" });
}

describe("results go to the enqueuer as mail", () => {
  test("a result is an outbox row for the enqueuer, not the runner", () => {
    const directory = fixture();
    settledTask(directory);

    deliverTaskResult(TEST_HERE, directory, Date.now(), settingsFor(directory), "t1");

    const row = mailRow(directory, "asker");
    expect(row).toBeDefined();
    if (row === undefined) throw new Error("result mail row was not queued");
    const payload = row.payload;
    const parsed = MESSAGE_ROW.safeParse(payload);
    expect(parsed.success).toBe(true);
    if (!parsed.success) throw new Error("result payload is not a message");
    expect(parsed.data.text).toContain("survey the repo");
    expect(parsed.data.text).toContain('"findings":3');
    expect(parsed.data.text).toContain("runner");
    expect(mailRow(directory, "runner")).toBeUndefined();
  });

  test("a failed task reports its error in the mail body", () => {
    const directory = fixture();
    settledTask(directory, "failed");

    deliverTaskResult(TEST_HERE, directory, Date.now(), settingsFor(directory), "t1");

    const row = mailRow(directory, "asker");
    expect(row).toBeDefined();
    if (row === undefined) throw new Error("failed result mail row was not queued");
    const payload = row.payload;
    const parsed = MESSAGE_ROW.safeParse(payload);
    expect(parsed.success).toBe(true);
    if (!parsed.success) throw new Error("failed result payload is not a message");
    expect(parsed.data.text).toContain("the tool blew up");
  });

  test("a cross-wall enqueuer gets no row and the task stays settled", () => {
    const directory = fixture();
    setSpace(directory, "asker", 10, "ask-space");
    setSpace(directory, "runner", 10, "run-space");
    settledTask(directory);

    deliverTaskResult(TEST_HERE, directory, Date.now(), settingsFor(directory), "t1");

    expect(mailRow(directory, "asker")).toBeUndefined();
    expect(mailRow(directory, "runner")).toBeUndefined();
    expect(taskState(directory, "t1")).toBe("done");
  });
});

describe("who may send a message", () => {
  test("refuses a message across the space wall by its reason", async () => {
    const directory = fixture();
    setSpace(directory, "asker", 10, "ask-space");
    setSpace(directory, "runner", 10, "run-space");

    expect((await rejection(message(stateFor(directory), { actor: "asker", target: "runner", text: "hello" }))).message)
      .toContain("space wall: actor space ask-space cannot write to target space run-space (runner)");
  });

  test("refuses a message with no caller to send it as", async () => {
    const directory = fixture();

    expect((await rejection(message(stateFor(directory), { target: "runner", text: "hello" }))).message).toContain("a message goes out as its caller");
  });

  test("requires a non-blank target and text", () => {
    expect(RPC_PARAMS.message.safeParse({ target: "  ", text: "hello" }).success).toBe(false);
    expect(RPC_PARAMS.message.safeParse({ target: "runner", text: "\t" }).success).toBe(false);
  });
});

describe("queueMessage", () => {
  test("queues a message naming its sender", () => {
    const directory = fixture();
    const { id } = queueMessage(TEST_HERE, directory, Date.now(), settingsFor(directory).fleet, "runner", { from: "asker", sender: "asker", text: "hello" });
    const row = selectOutboxMessage(directory, id);

    expect(row).toBeDefined();
    if (row === undefined) throw new Error("message row was not queued");
    expect(MESSAGE_ROW.safeParse(row.payload).success).toBe(true);
    expect(row.payload).toEqual({ action: "message", from: "asker", sender: "asker", text: "hello" });
  });
});

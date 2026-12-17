import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";



import {
  addTask,
  claimTask,
  listTasks,
  nextQueuedTask,
  reapTask,
  recordTaskFailure,
  takeOnTask,
} from "../src/queue.ts";
import { STALE_TASK_AGE_MS, taskIsStale } from "../src/protocol/shapes/queue.ts";
import { closeAllStores, orm } from "../src/store/connection.ts";
import { deleteSettledTasksBefore, taskState } from "../src/store/task-rows.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { seedAgentRow } from "./helpers/agent.ts";
import { sql } from "drizzle-orm";

const dirs: OrchDir[] = [];
afterEach(() => { closeAllStores(); while (dirs.length) removeTempDir(dirs.pop()!); });

function fixture(): OrchDir {
  const dir = tempOrchDir("orch-queue-reaping-");
  dirs.push(dir);
  const db = orm(dir);
  db.run(sql`INSERT INTO harnesses(id,name) VALUES ('pi','Pi')`);
  for (const [id, parent] of [
    ["orch-a", null], ["a1", "orch-a"],
    ["orch-b", null],
  ] as const) {
    seedAgentRow(dir, { id, spawnedBy: parent, cwd: "/repo", createdAt: 1 });
  }
  return dir;
}

function end(dir: OrchDir, agentId: string, at: number): void {
  orm(dir).run(sql`INSERT INTO agent_endings(agent_id,ended_at,closed_by) VALUES (${agentId},${at},NULL)`);
}

describe("Cq10/Cq11: unrunnable is a fact, stale is a clock, and only one of them is reapable", () => {
  test("a failed task whose scope is gone is unrunnable and survives every retention sweep", () => {
    const dir = fixture();
    const task = addTask(dir, Date.now(), "pack work", {}, "a1");
    expect(claimTask(dir, Date.now(), task.id, "a1", "d1")).toBe(true);
    expect(recordTaskFailure(dir, Date.now(), task.id, "boom").state).toBe("failed");
    end(dir, "a1", 2);
    end(dir, "orch-a", 3);
    // Settled work ages out; unrunnable work is not settled, it is stranded.
    expect(taskState(dir, task.id)).toBe("unrunnable");
    expect(deleteSettledTasksBefore(dir, Date.now() + 1_000)).toBe(0);
    expect(listTasks(dir).map((row) => row.id)).toEqual([task.id]);
    // Reaping it is the deliberate act, and it is available.
    expect(reapTask(dir, task.id, "orch-b")).toBe(true);
    expect(listTasks(dir)).toEqual([]);
  });

  test("unrunnable is about who is alive now — a new pack member makes it claimable again", () => {
    const dir = fixture();
    const task = addTask(dir, Date.now(), "pack work", {}, "a1");
    end(dir, "a1", 2);
    end(dir, "orch-a", 3);
    expect(taskState(dir, task.id)).toBe("unrunnable");
    seedAgentRow(dir, { id: "a2", spawnedBy: "orch-a", cwd: "/repo", createdAt: 4 });
    expect(taskState(dir, task.id)).toBe("queued");
    expect(nextQueuedTask(dir, "a2", 1)?.id).toBe(task.id);
    // And a task nobody can ever claim is exactly the one a reap refuses now.
    expect(() => reapTask(dir, task.id, "orch-b")).toThrow(/unrunnable/);
  });

  test("stale is surfaced beside its state and never deleted on age", () => {
    const dir = fixture();
    const task = addTask(dir, Date.now(), "left overnight", {}, "a1");
    orm(dir).run(sql`UPDATE tasks SET created_at=${Date.now() - STALE_TASK_AGE_MS - 1} WHERE id=${task.id}`);
    const listed = listTasks(dir)[0]!;
    expect(listed).toMatchObject({ id: task.id, state: "queued" });
    expect(taskIsStale(listed, Date.now())).toBe(true);
    expect(taskIsStale(listed, Date.parse(listed.createdAt) + STALE_TASK_AGE_MS - 1)).toBe(false);
    expect(deleteSettledTasksBefore(dir, Date.now() + 1_000)).toBe(0);
    expect(nextQueuedTask(dir, "a1", 1)?.id).toBe(task.id);
  });
});

describe("Cq12: an orphaned task has take-on, leave and reap, all deliberate", () => {
  test("take-on re-scopes to the taker's own pack and the work becomes claimable there", () => {
    const dir = fixture();
    const task = addTask(dir, Date.now(), "stranded", {}, "a1", { agentId: "a1" });
    end(dir, "a1", 2);
    expect(taskState(dir, task.id)).toBe("unrunnable");
    const taken = takeOnTask(dir, task.id, "orch-b");
    expect(taken).toMatchObject({ scopeAgentId: null, scopePackId: "orch-b", scopeSpaceId: null, state: "queued" });
    expect(nextQueuedTask(dir, "orch-b", 1)?.id).toBe(task.id);
    // Leaving it is doing nothing, so a second take-on has nothing to take.
    expect(() => takeOnTask(dir, task.id, "orch-b")).toThrow(/unrunnable/);
  });

  test("take-on refuses a taker that is not itself live", () => {
    const dir = fixture();
    const task = addTask(dir, Date.now(), "stranded", {}, "a1", { agentId: "a1" });
    end(dir, "a1", 2);
    end(dir, "orch-b", 2);
    expect(() => takeOnTask(dir, task.id, "orch-b")).toThrow(/live task taker/);
    expect(() => takeOnTask(dir, task.id, "nobody")).toThrow(/live task taker/);
  });
});

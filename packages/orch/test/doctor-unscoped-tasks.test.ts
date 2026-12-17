import { afterEach, describe, expect, test } from "bun:test";
import { addTask } from "../src/queue.ts";
import { checkUnscopedTasks, checkUnrunnableTasks } from "../src/daemon/server/doctor/presence.ts";
import { orm, closeAllStores } from "../src/store/connection.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { sql } from "drizzle-orm";

import { row } from "./helpers/rows.ts";
import type { OrchDir } from "../src/types/core.ts";
import { seedAgentRow } from "./helpers/agent.ts";
const directories: OrchDir[] = [];
function fixture(): OrchDir {
  const dir = tempOrchDir("orch-task-scope-doctor-"); directories.push(dir);
  const db = orm(dir);
  db.run(sql`INSERT INTO harnesses(id,name) VALUES ('pi','Pi')`);
  seedAgentRow(dir, { id: "a", cwd: "/tmp", createdAt: 1, kind: "session" });
  return dir;
}
afterEach(() => { closeAllStores(); while (directories.length) removeTempDir(directories.pop()!); });

describe("doctor task scopes", () => {
  test("a facade-enqueued task has exactly one typed scope", () => {
    const dir = fixture();
    addTask(dir, Date.now(), "scoped", {}, "a");
    expect(checkUnscopedTasks(dir, () => Date.now())).toMatchObject({ status: "ok", detail: "no unscoped tasks" });
  });

  test("the database rejects an unscoped task instead of keeping a legacy queue row", () => {
    const dir = fixture();
    expect(() => orm(dir).run(sql`INSERT INTO tasks(id,text,opts,enqueued_by,created_at) VALUES ('bad','x','{}','a',1)`)).toThrow();
    expect(checkUnscopedTasks(dir, () => Date.now()).status).toBe("ok");
  });

  test("reports a failed queue read instead of treating it as an empty queue", () => {
    const dir = tempOrchDir("orch-task-read-doctor-"); directories.push(dir);
    orm(dir).run(sql`DROP TABLE tasks`);

    const result = checkUnrunnableTasks(dir, () => Date.now());
    expect(result).toMatchObject({ id: "unrunnable-tasks", status: "fail" });
    expect(result.detail).toContain("Failed query: select");
  });

  test("doctor lists unrunnable tasks and deliberate resolutions without deleting", () => {
    const dir = fixture();
    addTask(dir, Date.now(), "orphan", {}, "a", { agentId: "a" });
    orm(dir).run(sql`INSERT INTO agent_endings(agent_id,ended_at,closed_by) VALUES ('a',2,NULL)`);
    const result = checkUnrunnableTasks(dir, () => Date.now());
    expect(result.status).toBe("warn");
    expect(result.detail).toContain("unrunnable");
    expect(result.detail).toContain("take it on");
    expect(result.detail).toContain("leave it");
    expect(result.detail).toContain("reap it");
    expect(row(orm(dir), sql`SELECT COUNT(*) AS count FROM tasks`)).toEqual({ count: 1 });
  });
});

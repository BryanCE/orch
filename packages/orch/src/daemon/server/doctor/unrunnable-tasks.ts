import type { OrchDir } from "../../../types/core.ts";
import { MS_PER_DAY } from "../../../units.ts";
import { existsSync } from "node:fs";
import { databasePath } from "../../../store/connection.ts";
import { tasksMissingScope } from "../../../store/task-rows.ts";
import { listTasks, type TaskRec } from "../../../queue.ts";
import { truncate } from "../../../text.ts";
import type { CheckResult } from "../../../types/doctor.ts";

function age(task: TaskRec, now: () => number): string {
  const created = Date.parse(task.createdAt);
  if (!Number.isFinite(created)) return "unknown age";
  const days = Math.max(0, Math.floor((now() - created) / MS_PER_DAY));
  return `${days}d`;
}

function taskLine(task: TaskRec): string {
  return `${task.id} | ${task.state} | ${truncate(task.text, 60)}`;
}

/** Surface unrunnable and stale work without attaching any automatic fix. */
export function checkUnrunnableTasks(orchDir: OrchDir, now: () => number): CheckResult {
  if (!existsSync(databasePath(orchDir))) {
    return { id: "unrunnable-tasks", label: "Unrunnable queue tasks", status: "ok", detail: "no queue" };
  }
  let tasks: TaskRec[];
  try {
    tasks = listTasks(orchDir);
  } catch {
    return { id: "unrunnable-tasks", label: "Unrunnable queue tasks", status: "ok", detail: "no queue" };
  }
  const missing = tasksMissingScope(orchDir);
  const missingIds = new Set(missing.map((item) => item.taskId));
  const unrunnable = tasks.filter((task) => task.state === "unrunnable" && !missingIds.has(task.id));
  const stale = tasks.filter((task) => task.stale && task.state === "queued" && !missingIds.has(task.id));
  if (!missing.length && !unrunnable.length && !stale.length) {
    return { id: "unrunnable-tasks", label: "Unrunnable queue tasks", status: "ok", detail: "no unrunnable or stale tasks" };
  }
  const lines: string[] = [];
  for (const item of missing) {
    lines.push(
      `task ${item.taskId}: recorded ${item.kind} scope=${item.scopeId}, but the real ${item.kind} row no longer exists; task is unrunnable. Fix: deliberately take it on, leave it, or reap it (never automatic)`,
    );
  }
  for (const task of unrunnable) {
    lines.push(`task ${taskLine(task)}: no live agent remains in its recorded scope. Fix: deliberately take it on, leave it, or reap it (never automatic)`);
  }
  for (const task of stale) {
    lines.push(`task ${taskLine(task)}: queued for ${age(task, now)} and still claimable (stale, not unrunnable). Fix: dispatch or claim it; never delete it on age`);
  }
  return {
    id: "unrunnable-tasks",
    label: "Unrunnable queue tasks",
    status: "warn",
    detail: lines.join("\n    "),
  };
}

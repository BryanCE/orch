import type { OrchDir } from "../../../types/core.ts";
import { MS_PER_SECOND, SECONDS_PER_MINUTE, MINUTES_PER_HOUR, HOURS_PER_DAY } from "../../../units.ts";
import * as filesystem from "node:fs";
import { basename } from "node:path";
import { presenceRoot } from "../../../presence/history.ts";
import { loadPresence, malformedPresenceDirs } from "../../../presence/store.ts";
import { listTasks, type TaskRec } from "../../../queue.ts";
import { countOf } from "../../../util.ts";
import { truncate } from "../../../text.ts";
import { agentView } from "../../../store/agent-view.ts";
export { checkUnrunnableTasks } from "./unrunnable-tasks.ts";
import type { PresenceEntry } from "../../../protocol/shapes/fleet.ts";
import type { CheckResult, IgnoredPresenceRecord } from "../../../types/doctor.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

function humanAge(ms: number): string {
  if (!Number.isFinite(ms) || ms < 0) return "unknown";
  const sec = Math.floor(ms / MS_PER_SECOND);
  if (sec < SECONDS_PER_MINUTE) return `${sec}s ago`;
  const min = Math.floor(sec / SECONDS_PER_MINUTE);
  if (min < MINUTES_PER_HOUR) return `${min}m ago`;
  const hr = Math.floor(min / MINUTES_PER_HOUR);
  if (hr < HOURS_PER_DAY) return `${hr}h ago`;
  return `${Math.floor(hr / HOURS_PER_DAY)}d ago`;
}

export function checkMalformedPresenceRecords(orchDir: OrchDir): CheckResult {
  if (!filesystem.existsSync(presenceRoot(orchDir))) {
    return { id: "malformed-presence", label: "Malformed presence records", status: "ok", detail: "no presence records", ignoredRecords: [] };
  }

  // The directory name IS the agent id: anything else — a
  // `<plexer>~<grouping>~<id>` key, a pane handle, a name — is a record no agent
  // answers to, whatever wrote it. `loadPresence` skips those entirely, because
  // they are not presence; doctor is the one caller that must SEE them, so it
  // reads the raw directory names instead of pretending they are entries.
  // An agent with no status row is not malformed: a driving session never reports one.
  const ignoredRecords: IgnoredPresenceRecord[] = malformedPresenceDirs(orchDir)
    .map((malformed) => ({ path: malformed.dir, reason: "malformed identity key" }));

  if (ignoredRecords.length) {
    return {
      id: "malformed-presence",
      label: "Malformed presence records",
      status: "fail",
      detail: `${countOf(ignoredRecords.length, "malformed presence record")}; orch clean can reap them\n    ${ignoredRecords.map((record) => `${record.path}: ${record.reason}`).join("\n    ")}`,
      ignoredRecords,
      fix: {
        description: `Reap ${countOf(ignoredRecords.length, "malformed presence record")}`,
        destructive: true,
        apply() {
          for (const record of ignoredRecords) filesystem.rmSync(record.path, { recursive: true, force: true });
        },
      },
    };
  }
  return { id: "malformed-presence", label: "Malformed presence records", status: "ok", detail: "no malformed presence records", ignoredRecords };
}

/** One human-legible line for a malformed-scope task — id, state, age, task snippet. */
function describeUnscopedTask(task: TaskRec, now: () => number): string {
  const age = Date.parse(task.createdAt);
  const seen = Number.isFinite(age) ? humanAge(now() - age) : "unknown";
  return `${task.id} | ${task.state} | queued ${seen} | ${truncate(task.text, 60)}`;
}

/**
 * Report tasks that violate exactly-one typed scope. The current schema rejects
 * these rows; this remains report-only for a store damaged outside orch.
 */
export function checkUnscopedTasks(orchDir: OrchDir, now: () => number): CheckResult {
  let tasks: TaskRec[];
  try {
    tasks = listTasks(orchDir);
  } catch {
    return { id: "unscoped-tasks", label: "Unscoped queue tasks", status: "ok", detail: "no queue" };
  }
  const unscoped = tasks.filter((task) =>
    [task.scopeAgentId, task.scopePackId, task.scopeSpaceId].filter((scope) => scope !== null).length !== 1,
  );
  if (!unscoped.length) {
    return { id: "unscoped-tasks", label: "Unscoped queue tasks", status: "ok", detail: "no unscoped tasks" };
  }
  return {
    id: "unscoped-tasks",
    label: "Unscoped queue tasks",
    status: "warn",
    detail: `${countOf(unscoped.length, "malformed-scope task")} (exactly one scope is required; orch clean can reap them):\n    ${unscoped.map((task) => describeUnscopedTask(task, now)).join("\n    ")}`,
  };
}

/** One dead agent as a human reads it: name, project, last report. */
function describeDeadAgent(orchDir: OrchDir, entry: PresenceEntry, now: () => number): string {
  const view = agentView(orchDir, entry.key);
  const name = view === null ? entry.key : view.name;
  const statusProject = entry.status?.project;
  const project = typeof statusProject === "string"
    ? statusProject
    : view === null ? "unknown" : basename(view.environment.cwd);
  const updatedAt = entry.status?.updatedAt;
  const seen = updatedAt === undefined || updatedAt === null ? "unknown" : humanAge(now() - updatedAt);
  return `${name} | project ${project} | last seen ${seen}`;
}

/** Dead agents whose rows are still in the store. orchd reaps them on its
 *  liveness tick; a row that stays is held by a task or grant still in flight. */
export async function checkDeadAgents(here: Here, orchDir: OrchDir, now: () => number): Promise<CheckResult> {
  await Promise.resolve();
  const dead = [...loadPresence(here, orchDir).values()].filter((entry) => entry.liveness === "dead");
  if (!dead.length) return { id: "dead-agents", label: "Dead agent rows", status: "ok", detail: "no dead agents in the store" };
  return {
    id: "dead-agents",
    label: "Dead agent rows",
    status: "warn",
    detail: `${countOf(dead.length, "dead agent")} still in the store; orchd reaps each one once no queued task or open grant holds it:\n    ${dead.map((entry) => describeDeadAgent(orchDir, entry, now)).join("\n    ")}`,
  };
}

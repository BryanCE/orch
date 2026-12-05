/** Facts about `task_states`: one task per input the view can meet, built in a fresh store with
 *  orch's own row writers, and the state the view reads back for each. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { endAgent, ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { insertSpace } from "../../../src/store/space-rows.ts";
import { enqueueTask, insertAttempt, insertCancellation, openIntake, settleAttempt, taskState } from "../../../src/store/task-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { TaskScope, TaskState } from "../../../src/types/queue.ts";
import { bendBool, bendDef, bendList, type FactsFile } from "../bend.ts";

const SCOPES = ["agent", "pack", "space"] as const;
type Scope = (typeof SCOPES)[number];
const ATTEMPTS = ["none", "open", "done", "failed"] as const;
type Attempt = (typeof ATTEMPTS)[number];

interface TaskInput { cancelled: boolean; scope: Scope; gone: boolean; attempt: Attempt }

/** Every input, in the order Tasks.domain() lists them. */
function domain(): TaskInput[] {
  return [false, true].flatMap((cancelled) => SCOPES.flatMap((scope) => [false, true].flatMap((gone) =>
    ATTEMPTS.map((attempt) => ({ cancelled, scope, gone, attempt })))));
}

const LIVE = "live";
const GONE = "gone";
const HARNESS = "pi";

/** Two root agents, one ended, and a space fed by each one's pack. */
function seed(dir: OrchDir): void {
  ensureHarness(dir, HARNESS, HARNESS, 1);
  for (const id of [LIVE, GONE]) {
    insertAgent(dir, { id, harnessId: HARNESS, host: hostIdentity(), cwd: dir, name: id, createdAt: 1 });
    insertSpace(dir, `space-${id}`, `space-${id}`, undefined, 1);
    openIntake(dir, id, `space-${id}`, 1);
  }
  endAgent(dir, GONE, 2, null);
}

function scopeOf(input: TaskInput): TaskScope {
  const agent = input.gone ? GONE : LIVE;
  if (input.scope === "agent") return { scopeAgentId: agent };
  if (input.scope === "pack") return { scopePackId: agent };
  return { scopeSpaceId: `space-${agent}` };
}

function build(dir: OrchDir, id: string, input: TaskInput): void {
  enqueueTask(dir, { id, text: id, opts: {}, enqueuedBy: LIVE, createdAt: 3, ...scopeOf(input) });
  if (input.attempt !== "none") insertAttempt(dir, id, LIVE, `dispatch-${id}`, 10);
  if (input.attempt === "done") settleAttempt(dir, id, 10, 20, "done", { result: "ok" });
  if (input.attempt === "failed") settleAttempt(dir, id, 10, 20, "failed", { error: "failed" });
  if (input.cancelled) insertCancellation(dir, id, LIVE, 30);
}

const SCOPE_TERMS: Record<Scope, string> = { agent: "Tasks.ScopeAgent{}", pack: "Tasks.ScopePack{}", space: "Tasks.ScopeSpace{}" };
const ATTEMPT_TERMS: Record<Attempt, string> = {
  none: "Tasks.NoAttempt{}",
  open: "Tasks.OpenAttempt{}",
  done: "Tasks.ClosedAttempt{Tasks.OutcomeDone{}}",
  failed: "Tasks.ClosedAttempt{Tasks.OutcomeFailed{}}",
};
const STATE_TERMS: Record<TaskState, string> = {
  queued: "Tasks.Queued{}",
  claimed: "Tasks.Claimed{}",
  done: "Tasks.Settled{Tasks.OutcomeDone{}}",
  failed: "Tasks.Settled{Tasks.OutcomeFailed{}}",
  cancelled: "Tasks.Cancelled{}",
  unrunnable: "Tasks.Unrunnable{}",
};

function row(input: TaskInput, state: TaskState): string {
  const fields = [bendBool(input.cancelled), SCOPE_TERMS[input.scope], bendBool(input.gone), ATTEMPT_TERMS[input.attempt], STATE_TERMS[state]];
  return `Tasks.TaskRow{${fields.join(", ")}}`;
}

export function facts(): FactsFile {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-tasks-")));
  try {
    seed(dir);
    const rows = domain().map((input, index) => {
      const id = `task-${index}`;
      build(dir, id, input);
      const state = taskState(dir, id);
      if (state === undefined) throw new Error(`task_states has no row for ${id}`);
      return row(input, state);
    });
    return { topic: "Tasks", defs: [bendDef("Every task input, and the state task_states reads for it.", "task_rows", "List<Tasks.TaskRow>", bendList(rows))] };
  } finally {
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}

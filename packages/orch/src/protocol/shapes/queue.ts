import { TASK_STATE } from "../enums.ts";
import { LANE } from "../lane.ts";
import { TARGET_REQUEST } from "./caller.ts";
import { nonBlank } from "./text.ts";
import { z } from "zod";
import { JSON_VALUE } from "./json.ts";
import { MS_PER_DAY } from "../../units.ts";

export const TASK_OPTIONS = z.strictObject({
  agent: z.string().optional().describe("The agent assigned to the task, when specified."),
  harness: z.string().optional().describe("The harness to use for the task, when specified."),
  model: z.string().optional().describe("The model to use for the task, when specified."),
  lane: LANE.optional().describe("The queue lane that receives the task, when specified."),
  constraints: z.record(z.string(), JSON_VALUE).optional().describe("Additional named JSON constraints for the task."),
}).catchall(JSON_VALUE).meta({ id: "TaskOptions", description: "A task's options: the named ones checked, any other key kept as sent." });
export type TaskOptions = z.infer<typeof TASK_OPTIONS>;

export const TASK_ATTEMPT_REC = z.strictObject({
  since: z.number().describe("When the attempt started, in milliseconds since the epoch."),
  until: z.number().nullable().describe("When the attempt ended, in milliseconds since the epoch, or null while it is running."),
  agentId: z.string().describe("The ID of the agent assigned to the attempt."),
  dispatchId: z.string().describe("The ID of the dispatch that ran the attempt."),
  outcome: z.enum(["done", "failed"]).nullable().describe("The attempt outcome, or null while it is running."),
  result: JSON_VALUE,
  error: z.string().nullable().describe("The attempt error message, or null when it succeeded."),
}).meta({ id: "TaskAttempt", description: "One recorded attempt to run a queued task." });
export type TaskAttemptRec = z.infer<typeof TASK_ATTEMPT_REC>;

export const TASK_REC = z.strictObject({
  id: z.string().describe("The task's unique ID."),
  text: z.string().describe("The task instructions."),
  opts: TASK_OPTIONS,
  enqueuedBy: z.string().describe("The ID of the agent that enqueued the task."),
  scopeAgentId: z.string().nullable().describe("The ID of the agent this task is scoped to, or null when it has no agent scope."),
  scopePackId: z.string().nullable().describe("The ID of the pack this task is scoped to, or null when it has no pack scope."),
  scopeSpaceId: z.string().nullable().describe("The ID of the space this task is scoped to, or null when it has no space scope."),
  createdAt: z.string().describe("When the task was created, as an ISO timestamp."),
  updatedAt: z.string().describe("When the task was last updated, as an ISO timestamp."),
  state: TASK_STATE,
  attempts: z.array(TASK_ATTEMPT_REC).describe("The task's recorded attempts, in order."),
  error: z.string().optional().describe("The task-level error message, when present."),
}).meta({ id: "Task", description: "A queued task and its current state." });
export type TaskRec = z.infer<typeof TASK_REC>;

/** How long a task stays queued before it reads as stale. */
export const STALE_TASK_AGE_MS = MS_PER_DAY;

/** Whether a task is still queued a day after it was made, as of `at`. Age alone never deletes
 *  a task: a stale task is still claimable. */
export function taskIsStale(task: Pick<TaskRec, "state" | "createdAt">, at: number): boolean {
  return task.state === "queued" && at - Date.parse(task.createdAt) >= STALE_TASK_AGE_MS;
}

export const PACK_INTAKE_REC = z.strictObject({
  packId: z.string().describe("The ID of the pack that accepted the task."),
  spaceId: z.string().describe("The ID of the space where the pack accepted the task."),
  since: z.number().describe("When the pack accepted the task, in milliseconds since the epoch."),
  until: z.number().nullable().describe("When the pack stopped accepting the task, in milliseconds since the epoch, or null while it remains active."),
}).meta({ id: "PackIntake", description: "A period during which a pack accepted queued tasks." });
export type PackIntakeRec = z.infer<typeof PACK_INTAKE_REC>;

export const TASK = z.strictObject({ task: TASK_REC }).meta({ id: "TaskEnvelope", description: "An envelope containing a queued task." });

export const QUEUE_TASK_REQUEST = TARGET_REQUEST.extend({ by: nonBlank.describe("The ID of the agent making the queued task request.") }).meta({ id: "QueueTaskRequest", description: "A governed request about one queued task, made by `by`." });

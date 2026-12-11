import { TASK_STATE } from "../enums.ts";
import { LANE } from "../lane.ts";
import { TARGET_REQUEST } from "./caller.ts";
import { nonBlank } from "./text.ts";
import { z } from "zod";

/** A task's options: the named ones checked, any other key kept as sent. */
export const TASK_OPTIONS = z.looseObject({
  agent: z.string().optional(),
  harness: z.string().optional(),
  model: z.string().optional(),
  lane: LANE.optional(),
  constraints: z.record(z.string(), z.unknown()).optional(),
}).meta({ id: "TaskOptions" });
export type TaskOptions = z.infer<typeof TASK_OPTIONS>;

export const TASK_ATTEMPT_REC = z.object({
  since: z.number(),
  until: z.number().nullable(),
  agentId: z.string(),
  dispatchId: z.string(),
  outcome: z.enum(["done", "failed"]).nullable(),
  result: z.unknown(),
  error: z.string().nullable(),
}).meta({ id: "TaskAttempt" });
export type TaskAttemptRec = z.infer<typeof TASK_ATTEMPT_REC>;

export const TASK_REC = z.object({
  id: z.string(),
  text: z.string(),
  opts: TASK_OPTIONS,
  enqueuedBy: z.string(),
  scopeAgentId: z.string().nullable(),
  scopePackId: z.string().nullable(),
  scopeSpaceId: z.string().nullable(),
  createdAt: z.string(),
  updatedAt: z.string(),
  state: TASK_STATE,
  stale: z.boolean(),
  attempts: z.array(TASK_ATTEMPT_REC),
  error: z.string().optional(),
}).meta({ id: "Task" });
export type TaskRec = z.infer<typeof TASK_REC>;

export const PACK_INTAKE_REC = z.object({ packId: z.string(), spaceId: z.string(), since: z.number(), until: z.number().nullable() }).meta({ id: "PackIntake" });
export type PackIntakeRec = z.infer<typeof PACK_INTAKE_REC>;

export const TASK = z.object({ task: TASK_REC }).meta({ id: "TaskEnvelope" });

/** A governed request about one queued task, made by `by`. */
export const QUEUE_TASK_REQUEST = TARGET_REQUEST.extend({ by: nonBlank }).meta({ id: "QueueTaskRequest" });

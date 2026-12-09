import { z } from "zod";
import { AGENT_STATES } from "../agent-state.ts";
import { TASK_STATES } from "../types/queue.ts";
import { HOST_IDENTITY } from "../daemon/client/fleet-schemas.ts";

/** What every event says about who it is about. */
const identity = {
  key: z.string(),
  ts: z.string(),
  /** Stamped once by the daemon as the event is published; (key, seq) is the event's identity. */
  seq: z.number().optional(),
  agent: z.string().nullable(),
  name: z.string().nullable().optional(),
  space: z.string().optional(),
  tab: z.string().nullable(),
  model: z.string().nullable(),
  /** The host the agent runs on, this machine included. */
  host: HOST_IDENTITY,
  spawnedBy: z.string().optional(),
  /** The orch id holding the open lease when the event was published; absent when nothing holds the agent. */
  holder: z.string().optional(),
  spawnedByLabel: z.string().optional(),
};

/** What a live agent reports about its run; present on transition and asking events only. */
const activity = {
  dispatchId: z.string().optional(),
  task: z.string().optional(),
  cost: z.number().optional(),
  lastError: z.string().optional(),
  lastText: z.string().optional(),
  reason: z.string().optional(),
  ctxPercent: z.number().optional(),
  tokens: z.object({
    input: z.number().optional(),
    output: z.number().optional(),
    cacheRead: z.number().optional(),
    cacheWrite: z.number().optional(),
  }).readonly().optional(),
  filesTouched: z.array(z.string()).readonly().optional(),
};

const identitySchema = z.object(identity).readonly();
const activitySchema = z.object(activity).readonly();
const transitionState = z.enum(AGENT_STATES).exclude(["asking"]);

/** `from` is the sender's name; a steer or dispatch typed at a raw session has none. */
export const NOTIFY_MAIL = z.object({ id: z.string(), from: z.string().nullable(), text: z.string() }).readonly();
export type NotifyMail = z.infer<typeof NOTIFY_MAIL>;

export const NOTIFY_EVENT = z.discriminatedUnion("type", [
  z.object({
    ...identity,
    ...activity,
    type: z.literal("transition"),
    oldState: z.enum(AGENT_STATES),
    newState: transitionState,
  }).readonly(),
  z.object({
    ...identity,
    ...activity,
    type: z.literal("asking"),
    oldState: z.enum(AGENT_STATES),
    newState: z.literal("asking"),
    askCount: z.number(),
    gaveUp: z.boolean(),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("message"),
    newState: z.literal("message"),
    dispatchId: z.string(),
    mail: NOTIFY_MAIL,
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("closed"),
    oldState: z.enum(AGENT_STATES),
    newState: z.literal("closed"),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("harness"),
    newState: z.literal("harness"),
    /** One event of the agent's harness, as its extension reported it: the harness's own name for it and a capped summary. */
    event: z.string(),
    summary: z.string(),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("task"),
    oldState: z.enum(TASK_STATES),
    newState: z.enum(TASK_STATES),
    task: z.string(),
    lastError: z.string().optional(),
  }).readonly(),
]);

export type NotifyEvent = z.infer<typeof NOTIFY_EVENT>;
export type EventIdentity = z.infer<typeof identitySchema>;
export type AgentActivity = z.infer<typeof activitySchema>;

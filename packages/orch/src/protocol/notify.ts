import { z } from "zod";
import { AGENT_STATE, TASK_STATE, TRANSITION_STATE } from "./enums.ts";
import { HOST_IDENTITY } from "./shapes/host.ts";
import { TOKEN_TOTALS } from "./token-totals.ts";

/** What every event says about who it is about. */
const identity = {
  key: z.string().describe("The key of the agent the event is about."),
  ts: z.string().describe("When the event happened."),
  seq: z.number().optional().describe("The sequence number the daemon stamps once as it publishes the event; the key and the sequence number together identify the event."),
  agent: z.string().nullable().describe("The agent's id, or null when the session has none."),
  name: z.string().nullable().optional().describe("The agent's name, or null when it has none."),
  space: z.string().optional().describe("The space the agent belongs to, when it has one."),
  tab: z.string().nullable().describe("The tab the agent runs in, or null when it has none."),
  model: z.string().nullable().describe("The model the agent runs, or null when none is known."),
  /** The host the agent runs on, this machine included. */
  host: HOST_IDENTITY,
  spawnedBy: z.string().optional().describe("The id of the agent that spawned this one, when another agent did."),
  holder: z.string().optional().describe("The orch id holding the open lease when the event was published; absent when nothing holds the agent."),
  spawnedByLabel: z.string().optional().describe("The label of the agent that spawned this one, when another agent did."),
};

/** What a live agent reports about its run; present on transition and asking events only. */
const activity = {
  dispatchId: z.string().optional().describe("The id of the dispatch the run belongs to."),
  task: z.string().optional().describe("The task the agent is working on."),
  cost: z.number().optional().describe("The run's cost."),
  lastError: z.string().optional().describe("The agent's last error."),
  lastText: z.string().optional().describe("The last text the agent produced."),
  reason: z.string().optional().describe("Why the event happened."),
  ctxPercent: z.number().optional().describe("How full the agent's context window is, as a percent."),
  tokens: TOKEN_TOTALS.readonly().optional(),
  filesTouched: z.array(z.string()).readonly().optional().describe("The files the agent has touched."),
};

const identitySchema = z.object(identity).readonly();
const activitySchema = z.object(activity).readonly();

export const NOTIFY_MAIL = z.object({ id: z.string().describe("The id of the mail."), from: z.string().nullable().describe("The sender's name, or null when a message or dispatch was typed at a raw session, which has none."), text: z.string().describe("The mail text.") }).readonly().meta({ id: "NotifyMail", description: "One mail an event delivers: its id, who sent it, and its text." });
export type NotifyMail = z.infer<typeof NOTIFY_MAIL>;

export const NOTIFY_EVENT = z.discriminatedUnion("type", [
  z.object({
    ...identity,
    ...activity,
    type: z.literal("transition").describe("The event kind: the agent changed state."),
    oldState: AGENT_STATE,
    newState: TRANSITION_STATE,
  }).readonly(),
  z.object({
    ...identity,
    ...activity,
    type: z.literal("asking").describe("The event kind: the agent is asking a question."),
    oldState: AGENT_STATE,
    newState: z.literal("asking").describe("The state the agent moves into: asking."),
    askCount: z.number().describe("How many times the agent has asked."),
    gaveUp: z.boolean().describe("Whether the agent gave up on the question, with no answer."),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("message").describe("The event kind: a mail message for the agent."),
    newState: z.literal("message").describe("The state the agent moves into: message."),
    dispatchId: z.string().describe("The id of the dispatch the message belongs to."),
    mail: NOTIFY_MAIL.describe("The mail the event delivers."),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("closed").describe("The event kind: the agent closed."),
    oldState: AGENT_STATE,
    newState: z.literal("closed").describe("The state the agent moves into: closed."),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("harness").describe("The event kind: an event from the agent's harness."),
    newState: z.literal("harness").describe("The state the agent moves into: harness."),
    event: z.string().describe("The harness's own name for the event, as its extension reported it."),
    summary: z.string().describe("A capped summary of the harness event."),
  }).readonly(),
  z.object({
    ...identity,
    type: z.literal("task").describe("The event kind: a task changed state."),
    oldState: TASK_STATE,
    newState: TASK_STATE,
    task: z.string().describe("The task that changed state."),
    lastError: z.string().optional().describe("The task's last error, when it has one."),
  }).readonly(),
]).meta({ id: "NotifyEvent", description: "One event the daemon publishes about an agent or a task: a state change, a question, a mail, a close, a harness event, or a task change." });

export type NotifyEvent = z.infer<typeof NOTIFY_EVENT>;
export type EventIdentity = z.infer<typeof identitySchema>;
export type AgentActivity = z.infer<typeof activitySchema>;

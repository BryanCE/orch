import { AGENT_STATE } from "../enums.ts";
import { nonBlank, optionalText, variant } from "./text.ts";
import { REPORTED_TOKENS } from "../token-totals.ts";
import { z } from "zod";

export const PROMPT_CHANGE = z.discriminatedUnion("kind", [
  variant("list", "Discriminator: the prompt entries are listed without changing them.", {}).meta({ id: "PromptChangeList", description: "The prompt entries are listed without changing them." }),
  variant("add", "Discriminator: one entry is appended to the prompt entries.", { entry: nonBlank.describe("The prompt entry to append.") }).meta({ id: "PromptChangeAdd", description: "One entry is appended to the prompt entries." }),
  variant("remove", "Discriminator: the entry at a position is removed.", { position: z.number().int().positive().describe("The position of the entry to remove, counted from one.") }).meta({ id: "PromptChangeRemove", description: "The entry at a position is removed from the prompt entries." }),
  variant("clear", "Discriminator: every prompt entry is removed.", {}).meta({ id: "PromptChangeClear", description: "Every prompt entry is removed." }),
  variant("set", "Discriminator: the prompt value is replaced.", { value: nonBlank.describe("The new prompt value."), base: z.string().min(1).nullable().describe("The directory the value is resolved against, or null when the host resolves it.") }).meta({ id: "PromptChangeSet", description: "The prompt value is replaced." }),
]).meta({ id: "PromptChange", description: "A change to the prompt entries: list, add, remove, clear, or set." });

export type PromptChange = z.infer<typeof PROMPT_CHANGE>;

export const BRIDGE_NOTIFICATION = z.strictObject({
  key: nonBlank.describe("The key of the agent whose state changed."),
  agent: z.string().nullable().describe("The agent's id, or null when the session has none."),
  tab: z.string().nullable().describe("The tab the agent runs in, or null when it has none."),
  model: z.string().nullable().describe("The model the agent runs, or null when none is known."),
  oldState: AGENT_STATE,
  newState: AGENT_STATE,
  ts: nonBlank.describe("When the state changed."),
  space: optionalText.describe("The space the agent belongs to, when it has one."),
  task: optionalText.describe("The task the agent is working on, when it has one."),
  lastError: optionalText.describe("The agent's last error, when it has one."),
  cost: z.number().optional().describe("The run's cost, when the agent reported one."),
});
/**
 * State-change payload handed to the composition root's notification sink.
 * Declared here, not imported from a backend, so the harness never depends on
 * which plexer (if any) delivers it.
 */
export type BridgeNotification = z.infer<typeof BRIDGE_NOTIFICATION>;

const MODEL_REF = z.strictObject({ provider: z.string().describe("The provider that serves the model."), id: z.string().describe("The model's id at that provider.") }).meta({ id: "ModelRef", description: "The model a run used." });

const RUN_FACTS = z.strictObject({
  model: MODEL_REF.nullish(),
  thinking: z.string().nullish().describe("The thinking level the run uses, as the harness names it."),
  task: z.string().nullish().describe("The task the run works on."),
  dispatchId: z.string().nullish().describe("The id of the dispatch that started the run."),
  tokens: REPORTED_TOKENS.nullish(),
  cost: z.number().nullish().describe("The run's cost."),
  turns: z.number().nullish().describe("The number of turns the run has taken."),
  sessionPath: z.string().nullish().describe("The path of the harness session the run writes."),
}).meta({ id: "RunFacts", description: "What an agent reports about its run, in a status patch and in its result alike." });


/** How much of its context window an agent has used. */
export const CONTEXT_USE = z.strictObject({
  tokens: z.number().describe("The context tokens in use."),
  percent: z.number().nullish().describe("The share of the context window in use, as a percent."),
}).meta({ id: "ContextUse", description: "How much of its context window an agent has used." });
export const STATUS_PATCH = RUN_FACTS.extend({
  state: AGENT_STATE.optional(),
  lastError: z.string().nullish().describe("The agent's last error."),
  lastText: z.string().nullish().describe("The last text the agent produced."),
  currentFile: z.string().nullish().describe("The file the agent is working on now."),
  filesTouched: z.array(z.string()).readonly().nullish().describe("The files the agent has touched."),
  context: CONTEXT_USE.nullish().describe("How full the agent's context window is."),
  sessionId: z.string().nullish().describe("The id of the harness session."),
  project: z.string().nullish().describe("The project the agent works in."),
  extensionHash: z.string().nullish().describe("The hash of the harness extension the agent runs."),
  startedAt: z.number().nullish().describe("When the run started, in epoch milliseconds."),
  finishedAt: z.number().nullish().describe("When the run finished, in epoch milliseconds."),
  blockedMessage: z.string().nullish().describe("Why the agent is blocked."),
}).meta({ id: "StatusPatch", description: "What a harness reports about its own current state." });
/**
 * What a harness reports about its own current state, over the daemon socket.
 * A PATCH: an absent field keeps the stored value, `null` clears it. Instants
 * are epoch millis (Rule 11). Identity, provenance, environment and tuning
 * are never in here; orch records those itself.
 */
export type StatusPatch = z.infer<typeof STATUS_PATCH>;

export const RESULT_REPORT = RUN_FACTS.extend({ text: z.string().describe("The turn's text."), finishedAt: z.number().describe("When the turn settled, in epoch milliseconds.") }).meta({ id: "ResultReport", description: "One settled turn, reported over the daemon socket." });
export type ResultReport = z.infer<typeof RESULT_REPORT>;

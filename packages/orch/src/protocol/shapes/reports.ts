import { AGENT_STATE } from "../enums.ts";
import { nonBlank, optionalText } from "./text.ts";
import { REPORTED_TOKENS } from "../token-totals.ts";
import { z } from "zod";

export const PROMPT_CHANGE = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("list") }),
  z.object({ kind: z.literal("add"), entry: nonBlank }),
  z.object({ kind: z.literal("remove"), position: z.number().int().positive() }),
  z.object({ kind: z.literal("clear") }),
  z.object({ kind: z.literal("set"), value: nonBlank, base: z.string().min(1).nullable() }),
]).meta({ id: "PromptChange" });

export type PromptChange = z.infer<typeof PROMPT_CHANGE>;

export const BRIDGE_NOTIFICATION = z.object({
  key: nonBlank,
  agent: z.string().nullable(),
  tab: z.string().nullable(),
  model: z.string().nullable(),
  oldState: AGENT_STATE,
  newState: AGENT_STATE,
  ts: nonBlank,
  space: optionalText,
  task: optionalText,
  lastError: optionalText,
  cost: z.number().optional(),
});
/**
 * State-change payload handed to the composition root's notification sink.
 * Declared here, not imported from a backend, so the harness never depends on
 * which plexer (if any) delivers it.
 */
export type BridgeNotification = z.infer<typeof BRIDGE_NOTIFICATION>;

/** The model a run used. */
const MODEL_REF = z.object({ provider: z.string(), id: z.string() }).meta({ id: "ModelRef" });

/** What an agent reports about its run, in a status patch and in its result alike. */
const RUN_FACTS = z.object({
  model: MODEL_REF.nullish(),
  thinking: z.string().nullish(),
  task: z.string().nullish(),
  dispatchId: z.string().nullish(),
  tokens: REPORTED_TOKENS.nullish(),
  cost: z.number().nullish(),
  turns: z.number().nullish(),
  sessionPath: z.string().nullish(),
}).meta({ id: "RunFacts" });

export const STATUS_PATCH = RUN_FACTS.extend({
  state: AGENT_STATE.optional(),
  lastError: z.string().nullish(),
  lastText: z.string().nullish(),
  currentFile: z.string().nullish(),
  filesTouched: z.array(z.string()).readonly().nullish(),
  context: z.object({ tokens: z.number(), percent: z.number().nullish() }).nullish(),
  sessionId: z.string().nullish(),
  project: z.string().nullish(),
  extensionHash: z.string().nullish(),
  startedAt: z.number().nullish(),
  finishedAt: z.number().nullish(),
  blockedMessage: z.string().nullish(),
}).meta({ id: "StatusPatch" });
/**
 * What a harness reports about its own current state, over the daemon socket.
 * A PATCH: an absent field keeps the stored value, `null` clears it. Instants
 * are epoch millis (Rule 11). Identity, provenance, environment and tuning
 * are never in here; orch records those itself.
 */
export type StatusPatch = z.infer<typeof STATUS_PATCH>;

export const RESULT_REPORT = RUN_FACTS.extend({ text: z.string(), finishedAt: z.number() }).meta({ id: "ResultReport" });
/** One settled turn, reported over the daemon socket. */
export type ResultReport = z.infer<typeof RESULT_REPORT>;

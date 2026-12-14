import { AGENT_STATE, LOG_LEVEL, RESULT_SOURCE } from "../enums.ts";
import { LOG_RECORD } from "./log.ts";
import { PANE_ANSWER } from "./pane.ts";
import { nonBlank, variant } from "./text.ts";
import { TOKEN_TOTALS } from "../token-totals.ts";
import { z } from "zod";
import { JSON_VALUE } from "./json.ts";

export const SESSION_VIEW_ENTRY = z.strictObject({
  role: z.enum(["user", "assistant", "tool"]).describe("Who produced the turn: the user, the assistant, or a tool."),
  text: z.string().optional().describe("The text of the turn, when it carries any."),
  toolCalls: z.array(z.strictObject({
    name: z.string().describe("The name of the tool that was called."),
    arg: z.string().describe("The argument the tool was called with, as text."),
  }).meta({ id: "SessionToolCall", description: "One tool call a turn made: the tool's name and its argument as text." })).readonly().optional().describe("The tool calls the turn made, in order."),
  tool: z.string().optional().describe("The name of the tool a tool turn ran."),
  isError: z.boolean().optional().describe("Whether the tool turn failed."),
  timestamp: z.string().optional().describe("When the turn happened, as the harness recorded it."),
}).meta({ id: "SessionViewEntry", description: "One content-bearing turn of a session view, normalized across harnesses." });
/**
 * One content-bearing turn in a session view, normalized across harnesses so
 * `orch tail`/`orch session` can render per-turn rows without importing any
 * per-harness session parser. Adapters emit only renderable turns; commands own
 * all layout (columns, role labels, timestamps, truncation, collapsing).
 */
export type SessionViewEntry = z.infer<typeof SESSION_VIEW_ENTRY>;

export const SESSION_VIEW = z.strictObject({
  state: AGENT_STATE.optional(),
  model: z.string().optional().describe("The model the agent ran on."),
  provider: z.string().optional().describe("The provider that served the model."),
  thinking: z.string().optional().describe("The reasoning text the agent recorded, when it recorded any."),
  task: z.string().optional().describe("The task the agent was given."),
  lastText: z.string().optional().describe("The text of the agent's last turn."),
  cost: z.number().optional().describe("The cost the session has accrued."),
  tokens: TOKEN_TOTALS.optional(),
  turns: z.number().optional().describe("How many turns the session has taken."),
  entries: z.array(SESSION_VIEW_ENTRY).readonly().optional().describe("The renderable turns of the session, in order."),
}).meta({ id: "SessionView", description: "Supplementary display data an adapter recovers from an agent's native session output." });
/** Supplementary display data an adapter can recover from its native session output. */
export type SessionView = z.infer<typeof SESSION_VIEW>;

const READ_MISSING = z.strictObject({
  kind: z.literal("missing").describe("Discriminator: marks a lookup that found nothing."),
  reason: z.string().describe("Why nothing was found."),
}).meta({ id: "ReadMissing", description: "A lookup that found nothing, and why." });

export const AGENT_READ =z.discriminatedUnion("kind", [
  variant("result", "Discriminator: reads the agent's result.", {}).meta({ id: "AgentReadResultVariant", description: "A request to read the agent's result." }),
  variant("tail", "Discriminator: reads the last lines of the agent's session.", {
    lines: z.number().int().positive().describe("How many lines to read."),
  }).meta({ id: "AgentReadTail", description: "A request to read the last lines of the agent's session." }),
  variant("session", "Discriminator: reads the agent's session view.", {}).meta({ id: "AgentReadSession", description: "A request to read the agent's session view." }),
  variant("screen", "Discriminator: reads the agent's screen.", {
    lines: z.number().int().positive().describe("How many lines of the screen to read."),
  }).meta({ id: "AgentReadScreen", description: "A request to read the agent's screen." }),
  variant("log", "Discriminator: reads the agent's log records.", {
    since: z.number().optional().describe("Only the records written at or after this time, in milliseconds since the epoch."),
    level: LOG_LEVEL.optional(),
    dispatch: nonBlank.optional().describe("Only the records of this dispatch."),
  }).meta({ id: "AgentReadLog", description: "A request to read the agent's log records." }),
]).meta({ id: "AgentRead", description: "What a caller asks to read of one agent." });
/** What a caller asks to read. */
export type AgentRead = z.infer<typeof AGENT_READ>;

function lookupOf<S extends z.ZodRawShape>(foundDescription: string, foundShape: S, description: string, id: string) {
  return z.discriminatedUnion("kind", [
    variant("found", `Discriminator: ${foundDescription}`, foundShape).meta({ id: `${id}Found`, description: foundDescription }),
    READ_MISSING,
  ]).describe(description);
}

export const AGENT_READING =z.discriminatedUnion("kind", [
  variant("result", "Discriminator: the answer to a result read.", {
    lookup: lookupOf("Marks a lookup that found the result.", {
      source: RESULT_SOURCE,
      payload: JSON_VALUE.describe("The result, in the shape its source gave it."),
    }, "Whether the agent's result was found.", "AgentResultLookup").meta({ id: "AgentResultLookup", description: "Whether the agent's result was found." }),
  }).meta({ id: "AgentReadingResult", description: "The answer to a result read." }),
  variant("tail", "Discriminator: the answer to a tail read.", {
    lookup: lookupOf("Marks a lookup that found the session.", {
      sessionPath: z.string().nullable().describe("The path of the agent's session file, or null when it has none."),
      view: SESSION_VIEW,
    }, "Whether the agent's session was found for the tail.", "AgentTailLookup").meta({ id: "AgentTailLookup", description: "Whether the agent's session was found for the tail." }),
  }).meta({ id: "AgentReadingTail", description: "The answer to a tail read." }),
  variant("session", "Discriminator: the answer to a session read.", {
    lookup: lookupOf("Marks a lookup that found the session.", {
      sessionPath: z.string().describe("The path of the agent's session file."),
      view: SESSION_VIEW.nullable(),
    }, "Whether the agent's session was found.", "AgentSessionLookup").meta({ id: "AgentSessionLookup", description: "Whether the agent's session was found." }),
  }).meta({ id: "AgentReadingSession", description: "The answer to a session read." }),
  variant("screen", "Discriminator: the answer to a screen read.", {
    lookup: z.discriminatedUnion("kind", [
      variant("found", "Discriminator: marks a lookup that found the screen.", {
        handle: z.string().describe("The handle of the pane the screen was read from."),
        text: z.string().describe("The text on the screen."),
      }).meta({ id: "AgentScreenLookupFound", description: "A lookup that found the screen." }),
      PANE_ANSWER,
    ]).meta({ id: "AgentScreenLookup", description: "Whether the agent's screen was read." }),
  }).meta({ id: "AgentReadingScreen", description: "The answer to a screen read." }),
  variant("log", "Discriminator: the answer to a log read.", {
    records: z.array(LOG_RECORD).describe("The log records read, oldest first."),
  }).meta({ id: "AgentReadingLog", description: "The answer to a log read." }),
]).meta({ id: "AgentReading", description: "The answer to an agent read, from the orchd whose store holds the agent." });
/** The answer to an {@link AgentRead}, of the same kind. */
export type AgentReading = z.infer<typeof AGENT_READING>;

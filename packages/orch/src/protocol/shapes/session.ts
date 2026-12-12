import { AGENT_STATE, LOG_LEVEL, RESULT_SOURCE } from "../enums.ts";
import { LOG_RECORD } from "./log.ts";
import { PANE_ANSWER } from "./pane.ts";
import { nonBlank } from "./text.ts";
import { TOKEN_TOTALS } from "../token-totals.ts";
import { z } from "zod";
import { JSON_VALUE } from "./json.ts";

export const SESSION_VIEW_ENTRY = z.object({
  role: z.enum(["user", "assistant", "tool"]).describe("Who produced the turn: the user, the assistant, or a tool."),
  text: z.string().optional().describe("The text of the turn, when it carries any."),
  toolCalls: z.array(z.object({
    name: z.string().describe("The name of the tool that was called."),
    arg: z.string().describe("The argument the tool was called with, as text."),
  })).readonly().optional().describe("The tool calls the turn made, in order."),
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

export const SESSION_VIEW = z.object({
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

const READ_MISSING = z.object({
  kind: z.literal("missing").describe("Marks a lookup that found nothing."),
  reason: z.string().describe("Why nothing was found."),
}).meta({ id: "ReadMissing", description: "A lookup that found nothing, and why." });

export const AGENT_READ =z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("result").describe("Reads the agent's result.") }),
  z.object({
    kind: z.literal("tail").describe("Reads the last lines of the agent's session."),
    lines: z.number().int().positive().describe("How many lines to read."),
  }),
  z.object({ kind: z.literal("session").describe("Reads the agent's session view.") }),
  z.object({
    kind: z.literal("screen").describe("Reads the agent's screen."),
    lines: z.number().int().positive().describe("How many lines of the screen to read."),
  }),
  z.object({
    kind: z.literal("log").describe("Reads the agent's log records."),
    since: z.number().optional().describe("Only the records written at or after this time, in milliseconds since the epoch."),
    level: LOG_LEVEL.optional(),
    dispatch: nonBlank.optional().describe("Only the records of this dispatch."),
  }),
]).meta({ id: "AgentRead", description: "What a caller asks to read of one agent." });
/** What a caller asks to read. */
export type AgentRead = z.infer<typeof AGENT_READ>;

export const AGENT_READING =z.discriminatedUnion("kind", [
  z.object({
    kind: z.literal("result").describe("The answer to a result read."),
    lookup: z.discriminatedUnion("kind", [
      z.object({
        kind: z.literal("found").describe("Marks a lookup that found the result."),
        source: RESULT_SOURCE,
        payload: JSON_VALUE.describe("The result, in the shape its source gave it."),
      }),
      READ_MISSING,
    ]).describe("Whether the agent's result was found."),
  }),
  z.object({
    kind: z.literal("tail").describe("The answer to a tail read."),
    lookup: z.discriminatedUnion("kind", [
      z.object({
        kind: z.literal("found").describe("Marks a lookup that found the session."),
        sessionPath: z.string().nullable().describe("The path of the agent's session file, or null when it has none."),
        view: SESSION_VIEW,
      }),
      READ_MISSING,
    ]).describe("Whether the agent's session was found for the tail."),
  }),
  z.object({
    kind: z.literal("session").describe("The answer to a session read."),
    lookup: z.discriminatedUnion("kind", [
      z.object({
        kind: z.literal("found").describe("Marks a lookup that found the session."),
        sessionPath: z.string().describe("The path of the agent's session file."),
        view: SESSION_VIEW.nullable(),
      }),
      READ_MISSING,
    ]).describe("Whether the agent's session was found."),
  }),
  z.object({
    kind: z.literal("screen").describe("The answer to a screen read."),
    lookup: z.discriminatedUnion("kind", [
      z.object({
        kind: z.literal("found").describe("Marks a lookup that found the screen."),
        handle: z.string().describe("The handle of the pane the screen was read from."),
        text: z.string().describe("The text on the screen."),
      }),
      PANE_ANSWER,
    ]).describe("Whether the agent's screen was read."),
  }),
  z.object({
    kind: z.literal("log").describe("The answer to a log read."),
    records: z.array(LOG_RECORD).describe("The log records read, oldest first."),
  }),
]).meta({ id: "AgentReading", description: "The answer to an agent read, from the orchd whose store holds the agent." });
/** The answer to an {@link AgentRead}, of the same kind. */
export type AgentReading = z.infer<typeof AGENT_READING>;

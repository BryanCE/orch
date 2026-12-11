import { AGENT_STATE, LOG_LEVEL, RESULT_SOURCE } from "../enums.ts";
import { LOG_RECORD } from "./log.ts";
import { PANE_ANSWER } from "./pane.ts";
import { nonBlank } from "./text.ts";
import { TOKEN_TOTALS } from "../token-totals.ts";
import { z } from "zod";

export const SESSION_VIEW_ENTRY = z.object({
  role: z.enum(["user", "assistant", "tool"]),
  text: z.string().optional(),
  toolCalls: z.array(z.object({ name: z.string(), arg: z.string() })).readonly().optional(),
  tool: z.string().optional(),
  isError: z.boolean().optional(),
  timestamp: z.string().optional(),
}).meta({ id: "SessionViewEntry" });
/**
 * One content-bearing turn in a session view, normalized across harnesses so
 * `orch tail`/`orch session` can render per-turn rows without importing any
 * per-harness session parser. Adapters emit only renderable turns; commands own
 * all layout (columns, role labels, timestamps, truncation, collapsing).
 */
export type SessionViewEntry = z.infer<typeof SESSION_VIEW_ENTRY>;

export const SESSION_VIEW = z.object({
  state: AGENT_STATE.optional(),
  model: z.string().optional(),
  provider: z.string().optional(),
  thinking: z.string().optional(),
  task: z.string().optional(),
  lastText: z.string().optional(),
  cost: z.number().optional(),
  tokens: TOKEN_TOTALS.optional(),
  turns: z.number().optional(),
  entries: z.array(SESSION_VIEW_ENTRY).readonly().optional(),
}).meta({ id: "SessionView" });
/** Supplementary display data an adapter can recover from its native session output. */
export type SessionView = z.infer<typeof SESSION_VIEW>;

const READ_MISSING = z.object({ kind: z.literal("missing"), reason: z.string() }).meta({ id: "ReadMissing" });

/** What a caller asks to read of one agent. */
export const AGENT_READ = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("result") }),
  z.object({ kind: z.literal("tail"), lines: z.number().int().positive() }),
  z.object({ kind: z.literal("session") }),
  z.object({ kind: z.literal("screen"), lines: z.number().int().positive() }),
  z.object({
    kind: z.literal("log"),
    since: z.number().optional(),
    level: LOG_LEVEL.optional(),
    dispatch: nonBlank.optional(),
  }),
]).meta({ id: "AgentRead" });
/** What a caller asks to read. */
export type AgentRead = z.infer<typeof AGENT_READ>;

/** The answer to an agent read, from the orchd whose store holds the agent. */
export const AGENT_READING = z.discriminatedUnion("kind", [
  z.object({
    kind: z.literal("result"),
    lookup: z.discriminatedUnion("kind", [
      z.object({ kind: z.literal("found"), source: RESULT_SOURCE, payload: z.unknown() }),
      READ_MISSING,
    ]),
  }),
  z.object({
    kind: z.literal("tail"),
    lookup: z.discriminatedUnion("kind", [
      z.object({ kind: z.literal("found"), sessionPath: z.string().nullable(), view: SESSION_VIEW }),
      READ_MISSING,
    ]),
  }),
  z.object({
    kind: z.literal("session"),
    lookup: z.discriminatedUnion("kind", [
      z.object({ kind: z.literal("found"), sessionPath: z.string(), view: SESSION_VIEW.nullable() }),
      READ_MISSING,
    ]),
  }),
  z.object({
    kind: z.literal("screen"),
    lookup: z.discriminatedUnion("kind", [z.object({ kind: z.literal("found"), handle: z.string(), text: z.string() }), PANE_ANSWER]),
  }),
  z.object({ kind: z.literal("log"), records: z.array(LOG_RECORD) }),
]).meta({ id: "AgentReading" });
/** The answer to an {@link AgentRead}, of the same kind. */
export type AgentReading = z.infer<typeof AGENT_READING>;

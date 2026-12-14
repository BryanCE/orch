import { LOG_LEVEL } from "../enums.ts";
import { z } from "zod";

export const LOG_RECORD = z.strictObject({
  proc: z.enum(["orchd", "cli"]).describe("The process that wrote the line: the daemon or the CLI."),
  pid: z.number().int().describe("The id of the process that wrote the line."),
  at: z.number().describe("When the line was written, in milliseconds since the epoch."),
  level: LOG_LEVEL,
  event: z.string().min(1).describe("The event the line records."),
  correlationId: z.string().optional().describe("The id of the dispatch the line belongs to."),
  agentId: z.string().optional().describe("The agent the line is about."),
  fields: z.record(z.string(), z.union([z.string(), z.number(), z.boolean(), z.null()])).optional().describe("Extra values the line carries, by name."),
}).meta({ id: "LogRecord", description: "One line of orch's log, as a log read returns it." });
export type LogRecord = z.infer<typeof LOG_RECORD>;

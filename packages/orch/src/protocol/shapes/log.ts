import { LOG_LEVEL } from "../enums.ts";
import { z } from "zod";

/** One line of orch's log, as a log read returns it. */
export const LOG_RECORD = z.object({
  proc: z.enum(["orchd", "cli"]),
  pid: z.number().int(),
  at: z.number(),
  level: LOG_LEVEL,
  event: z.string().min(1),
  correlationId: z.string().optional(),
  agentId: z.string().optional(),
  fields: z.record(z.string(), z.union([z.string(), z.number(), z.boolean(), z.null()])).optional(),
}).meta({ id: "LogRecord" });
export type LogRecord = z.infer<typeof LOG_RECORD>;

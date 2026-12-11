import { z } from "zod";

/** Token counts a harness reports for a run; each count is absent when the harness does not report it. */
export const TOKEN_TOTALS = z.object({
  input: z.number().optional(),
  output: z.number().optional(),
  cacheRead: z.number().optional(),
  cacheWrite: z.number().optional(),
}).meta({ id: "TokenTotals" });
/** Token counts in an agent's report: a report carries all four. */
export const REPORTED_TOKENS = TOKEN_TOTALS.required().meta({ id: "ReportedTokens" });
export type TokenTotals = z.infer<typeof TOKEN_TOTALS>;

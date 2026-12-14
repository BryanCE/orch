import { z } from "zod";

/** Token counts a harness reports for a run; each count is absent when the harness does not report it. */
export const TOKEN_TOTALS = z.strictObject({
  input: z.number().optional().describe("The number of input tokens used."),
  output: z.number().optional().describe("The number of output tokens generated."),
  cacheRead: z.number().optional().describe("The number of cached input tokens read."),
  cacheWrite: z.number().optional().describe("The number of input tokens written to the cache."),
}).meta({ id: "TokenTotals", description: "Token counts reported by a harness, when available." });
export const REPORTED_TOKENS = TOKEN_TOTALS.required().meta({ id: "ReportedTokens", description: "All four token counts in an agent's report." });
export type TokenTotals = z.infer<typeof TOKEN_TOTALS>;

import { z } from "zod";

export const EVENT_LOG_PLACE = z.strictObject({
  log: z.string().describe("The ID of the event log that issued this position."),
  seq: z.number().int().describe("The event sequence number at this position."),
}).meta({ id: "EventLogPlace", description: "A sequence position tied to the event log that issued it." });
export type EventLogPlace = z.infer<typeof EVENT_LOG_PLACE>;

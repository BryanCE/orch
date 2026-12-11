import { z } from "zod";

/** A sequence position tied to the event log that issued it. */
export const EVENT_LOG_PLACE = z.object({ log: z.string(), seq: z.number().int() }).meta({ id: "EventLogPlace" });
export type EventLogPlace = z.infer<typeof EVENT_LOG_PLACE>;

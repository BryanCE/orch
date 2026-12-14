import { z } from "zod";
import { PRESENCE_SCHEMA } from "../../presence/schema.ts";

/** A JSON object appended as one presence history line. */
export const PRESENCE_RECORD = z.record(z.string(), z.unknown()).meta({
  id: "PresenceRecord",
  description: "A presence record written as one JSON object.",
});
export type PresenceRecord = z.infer<typeof PRESENCE_RECORD>;

/** The schema number stamped into the agent's on-disk status record. */
export const PRESENCE_STAMP = z.literal(PRESENCE_SCHEMA).meta({
  id: "PresenceStamp",
  description: "The current schema number stamped into an agent's status record.",
});

/** One append-only presence history line. */
export const PRESENCE_HISTORY_LINE = PRESENCE_RECORD.meta({
  id: "PresenceHistoryLine",
  description: "One JSON object appended to a presence history file.",
});

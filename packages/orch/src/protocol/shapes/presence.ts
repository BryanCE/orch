import { z } from "zod";

/** A JSON object appended as one presence history line. */
export const PRESENCE_RECORD = z.record(z.string(), z.unknown()).meta({
  id: "PresenceRecord",
  description: "A presence record written as one JSON object.",
});
export type PresenceRecord = z.infer<typeof PRESENCE_RECORD>;

/** One append-only presence history line. */
export const PRESENCE_HISTORY_LINE = PRESENCE_RECORD.meta({
  id: "PresenceHistoryLine",
  description: "One JSON object appended to a presence history file.",
});

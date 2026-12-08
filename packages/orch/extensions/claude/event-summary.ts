// One Claude event as a line of text for orchd's event log. Pure: the mod and the hook shim both use it.
import { isRecord } from "orch/core/json.ts";
import { truncate } from "orch/core/text.ts";
import { EVENT_ENVELOPE_FIELDS } from "./vocabulary.ts";

function isScalar(value: unknown): value is string | number | boolean {
  return typeof value === "string" || typeof value === "number" || typeof value === "boolean";
}

/** `field=value` for each text, number and boolean field of `record`, its name under `prefix`. */
function scalarFields(record: Readonly<Record<string, unknown>>, prefix: string): string[] {
  return Object.entries(record).flatMap(([field, value]) => (isScalar(value) ? [`${prefix}${field}=${String(value)}`] : []));
}

/** The event's own fields and the fields one level beneath them, cut at `maxChars`. What every event
 *  of a session repeats is left out. An event that is no object has no summary. */
export function eventSummary(event: unknown, maxChars: number): string {
  if (!isRecord(event)) return "";
  const own = Object.fromEntries(Object.entries(event).filter(([field]) => !EVENT_ENVELOPE_FIELDS.has(field)));
  const nested = Object.entries(own).flatMap(([field, value]) => (isRecord(value) ? scalarFields(value, `${field}.`) : []));
  return truncate([...scalarFields(own, ""), ...nested].join(" "), maxChars);
}

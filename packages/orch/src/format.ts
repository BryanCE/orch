import { MS_PER_SECOND, SECONDS_PER_MINUTE, SECONDS_PER_HOUR, SECONDS_PER_DAY } from "./units.ts";

/** Format an epoch-millisecond timestamp for deterministic human-readable output. */
export function formatTimestamp(timestamp: number, precision: "minute" | "second" = "second"): string {
  const when = new Date(timestamp);
  if (!Number.isFinite(when.getTime())) return "?";
  const formatted = when.toISOString().replace("T", " ");
  return precision === "minute" ? formatted.slice(0, 16) : formatted.slice(0, 19);
}

/** A host whose link is down, said for a person: `bryan-swe offline, last seen 4m ago`, or
 *  `bryan-swe never reached`. */
export function formatHostOffline(host: string, lastSeen: number | null, now: number): string {
  return lastSeen === null ? `${host} never reached` : `${host} offline, last seen ${formatAge(lastSeen, now)} ago`;
}

/** How long ago an instant was, coarsest unit first: 42s, 5m, 3h, 2d. `?` for a value that names no instant. */
export function formatAge(ts: unknown, now = Date.now()): string {
  const when = typeof ts === "number"
    ? ts
    : new Date(typeof ts === "string" ? ts : JSON.stringify(ts) ?? "").getTime();
  if (!Number.isFinite(when)) return "?";
  const seconds = Math.max(0, Math.floor((now - when) / MS_PER_SECOND));
  if (seconds < SECONDS_PER_MINUTE) return `${seconds}s`;
  if (seconds < SECONDS_PER_HOUR) return `${Math.floor(seconds / SECONDS_PER_MINUTE)}m`;
  if (seconds < SECONDS_PER_DAY) return `${Math.floor(seconds / SECONDS_PER_HOUR)}h`;
  return `${Math.floor(seconds / SECONDS_PER_DAY)}d`;
}

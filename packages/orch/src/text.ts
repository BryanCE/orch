// Text atoms with no I/O. A harness mod bundles this module, so it imports nothing.
/** A non-blank string field, trimmed; undefined when absent, blank, or not a string. */
export function textValue(value: unknown): string | undefined {
  if (typeof value !== "string" || !value.trim()) return undefined;
  return value.trim();
}

/** The elided-tail marker. ASCII, for the same reason the table rule is: U+2026
 *  reaches a cp1252 console as "â¦". */
const ELLIPSIS = "...";

/**
 * Shorten `text` to at most `max` characters, ellipsis included.
 *
 * The ellipsis counts toward the budget — the result is never longer than
 * `max`, which is what makes this safe for fixed-width table columns.
 */
export function truncate(value: string, max: number): string {
  const text = String(value ?? "");
  if (text.length <= max) return text;
  return max <= ELLIPSIS.length
    ? text.slice(0, cutPoint(text, max))
    : text.slice(0, cutPoint(text, max - ELLIPSIS.length)) + ELLIPSIS;
}

/** The index to cut `text` at: one unit earlier when the cut would leave a high surrogate without its low surrogate. */
function cutPoint(text: string, end: number): number {
  const before = text.charCodeAt(end - 1);
  const after = text.charCodeAt(end);
  const splitsPair = before >= 0xd800 && before <= 0xdbff && after >= 0xdc00 && after <= 0xdfff;
  return splitsPair ? end - 1 : end;
}

/** {@link truncate} over an optional field: undefined in, undefined out. */
export function truncateOptional(value: unknown, max: number): string | undefined {
  const text = textValue(value);
  return text === undefined ? undefined : truncate(text, max);
}

/** True when `name` is one of `roots`, or a name nested under one: that root, `separator`, then more. */
export function isNameUnderAny(name: string, roots: readonly string[], separator: string): boolean {
  return roots.some((root) => name === root || name.startsWith(`${root}${separator}`));
}

/** The first value that is a non-empty string, or the empty string when none is. */
export function firstNonEmptyText(...values: (string | null | undefined)[]): string {
  return values.find((value) => Boolean(value)) ?? "";
}

/** The value, or undefined when it is the empty string: an empty environment variable or field names nothing. */
export function nonEmpty(value: string | undefined): string | undefined {
  return value === "" ? undefined : value;
}

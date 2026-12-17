import { z } from "zod";
import { PLEXER_TIMEOUTS } from "../config.ts";
import { forgetFailedRead } from "../util.ts";

/** One read of a plexer list: when it started, and its answer, held while the read still runs. */
export interface CliCacheEntry {
  readonly at: number;
  readonly value: Promise<unknown>;
}

export type CliCacheLookup =
  | { readonly kind: "miss"; readonly key: string }
  | { readonly kind: "hit"; readonly key: string; readonly value: Promise<unknown> };

export function findFreshCacheEntry(
  cache: ReadonlyMap<string, CliCacheEntry>,
  args: readonly string[],
  ttlMs: number,
): CliCacheLookup {
  const key = args.join(" ");
  const cached = cache.get(key);
  if (cached && performance.now() - cached.at < ttlMs) return { kind: "hit", key, value: cached.value };
  return { kind: "miss", key };
}

/** args' cached read while it is younger than the plexer list cache, else a new read, shared by every
 *  caller that asks while it runs. A read that fails is forgotten. */
export function cachedRead(cache: Map<string, CliCacheEntry>, args: readonly string[], read: () => Promise<unknown>): Promise<unknown> {
  const cached = findFreshCacheEntry(cache, args, PLEXER_TIMEOUTS.listCacheMs);
  if (cached.kind === "hit") return cached.value;
  const entry: CliCacheEntry = { at: performance.now(), value: read() };
  cache.set(cached.key, entry);
  forgetFailedRead(cache, cached.key, entry, entry.value);
  return entry.value;
}

export function buildCommandFailure(command: string, args: readonly string[], detail: string): string {
  return `${command} ${args.join(" ")} failed: ${detail}`;
}

export function parseCliJson<S extends z.ZodType>(
  value: unknown,
  schema: S,
  command: string,
  createError: (message: string) => Error,
): z.output<S> {
  const parsed = schema.safeParse(value);
  if (!parsed.success) {
    const issues = parsed.error.issues.map((issue) => issue.message).join(", ");
    throw createError(`${command} answered an unexpected shape: ${issues}`);
  }
  return parsed.data;
}

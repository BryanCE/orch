import { z } from "zod";
import { PLEXER_TIMEOUTS } from "../config.ts";

export interface CliCacheEntry {
  readonly at: number;
  readonly value: unknown;
}

export type CliCacheLookup =
  | { readonly kind: "miss"; readonly key: string }
  | { readonly kind: "hit"; readonly key: string; readonly value: unknown };

export function findFreshCacheEntry(
  cache: ReadonlyMap<string, CliCacheEntry>,
  args: readonly string[],
  ttlMs: number,
): CliCacheLookup {
  const key = args.join(" ");
  const cached = cache.get(key);
  if (cached && Date.now() - cached.at < ttlMs) return { kind: "hit", key, value: cached.value };
  return { kind: "miss", key };
}

/** args' cached value while it is younger than the plexer list cache, else what read gives, cached. A throw from read caches nothing. */
export function cachedRead(cache: Map<string, CliCacheEntry>, args: readonly string[], read: () => unknown): unknown {
  const cached = findFreshCacheEntry(cache, args, PLEXER_TIMEOUTS.listCacheMs);
  if (cached.kind === "hit") return cached.value;
  const value = read();
  cache.set(cached.key, { at: Date.now(), value });
  return value;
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

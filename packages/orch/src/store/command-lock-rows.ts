import type { OrchDir } from "../types/core.ts";
import { and, eq, inArray, isNull } from "drizzle-orm";
import { orm, withTransaction } from "./connection.ts";
import { commandLocks } from "../db/schema.ts";
import type { HostedProcess } from "../protocol/shapes/caller.ts";

export type CommandLockRow = typeof commandLocks.$inferSelect;

/** The held rows for these patterns, whoever holds them. */
export function selectCommandLocks(orchDir: OrchDir, patterns: readonly string[]): CommandLockRow[] {
  if (patterns.length === 0) return [];
  return orm(orchDir).select().from(commandLocks).where(inArray(commandLocks.pattern, [...patterns])).all();
}

/** Every held row, whoever holds it. */
export function selectAllCommandLocks(orchDir: OrchDir): CommandLockRow[] {
  return orm(orchDir).select().from(commandLocks).all();
}

/** Take every pattern at once, replacing rows whose holder is gone. */
export function takeCommandLocks(orchDir: OrchDir, rows: readonly CommandLockRow[], stale: readonly string[]): void {
  withTransaction(orchDir, () => {
    const db = orm(orchDir);
    if (stale.length) db.delete(commandLocks).where(inArray(commandLocks.pattern, [...stale])).run();
    if (rows.length) db.insert(commandLocks).values([...rows]).run();
  });
}

/** Drop every pattern one `orch lock` process instance holds; returns the patterns dropped. */
export function releaseCommandLocks(orchDir: OrchDir, process: HostedProcess): string[] {
  const token = process.startToken === null ? isNull(commandLocks.startToken) : eq(commandLocks.startToken, process.startToken);
  const where = and(eq(commandLocks.hostId, process.host), eq(commandLocks.pid, process.pid), token);
  return withTransaction(orchDir, () => {
    const db = orm(orchDir);
    const patterns = db.select({ pattern: commandLocks.pattern }).from(commandLocks).where(where).all().map((row) => row.pattern);
    db.delete(commandLocks).where(where).run();
    return patterns;
  });
}

/** The `orch lock` process instance holding a row, on the host it runs on. */
export function lockHolder(row: CommandLockRow): HostedProcess {
  return { host: row.hostId, pid: row.pid, startToken: row.startToken };
}

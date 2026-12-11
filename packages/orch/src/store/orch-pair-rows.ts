// Which leading orchs the human paired. One row per pair, its two ids in sorted order.
import { and, eq, or } from "drizzle-orm";
import { orchPairs } from "../db/schema.ts";
import { orm } from "./connection.ts";
import type { OrchDir } from "../types/core.ts";

/** Two different leads, in the order the store keeps them. */
export interface OrchPair {
  readonly low: string;
  readonly high: string;
}

/** The pair two leads make. A lead is never its own pair. */
export function orchPair(first: string, second: string): OrchPair {
  if (first === second) throw new Error("name two different orchs: a lead is never paired with itself");
  return first < second ? { low: first, high: second } : { low: second, high: first };
}

/** Record a pair. Pairing two leads again changes nothing. */
export function insertOrchPair(orchDir: OrchDir, pair: OrchPair, now: number): void {
  orm(orchDir).insert(orchPairs).values({ ...pair, pairedAt: now }).onConflictDoNothing().run();
}

/** Remove a pair. False when the two leads were not paired. */
export function deleteOrchPair(orchDir: OrchDir, pair: OrchPair): boolean {
  return orm(orchDir).delete(orchPairs).where(and(eq(orchPairs.low, pair.low), eq(orchPairs.high, pair.high))).run().changes > 0;
}

/** The ids of every lead paired with this one. */
export function pairedOrchIds(orchDir: OrchDir, id: string): Set<string> {
  const rows = orm(orchDir).select().from(orchPairs).where(or(eq(orchPairs.low, id), eq(orchPairs.high, id))).all();
  return new Set(rows.map((row) => (row.low === id ? row.high : row.low)));
}

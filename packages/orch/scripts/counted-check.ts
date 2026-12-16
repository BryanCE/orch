#!/usr/bin/env bun
/**
 * The one counted check: a rule names primitives, and each runtime file's count of each must be
 * covered by the rule's two lists.
 * - the allowed list: the uses kept on purpose. Each entry is `{ count, reason }`.
 * - the baseline: the uses that existed when the rule landed and are still to be removed. It only
 *   shrinks: a count below it fails until the baseline is lowered (`--prune` lowers every one).
 *   Never raise an entry or add one.
 */
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, relative, resolve } from "node:path";

export const repoRoot = resolve(import.meta.dirname, "..", "..", "..");

/** A tree to scan, the files in it that are runtime code, and the primitives of its language. */
export interface Tree {
  readonly root: string;
  readonly keep: (name: string) => boolean;
  readonly primitives: readonly (readonly [string, RegExp])[];
}

/** One counted rule: what it scans, where its two lists are, and what it tells the author of a new use. */
export interface CountedRule {
  /** The check's name as the package script spells it, such as `check:timers`. */
  readonly name: string;
  /** What one counted use is called in the summary line, in the plural. */
  readonly uses: string;
  readonly trees: readonly Tree[];
  readonly allowedPath: string;
  readonly baselinePath: string;
  /** What to do about a use neither list covers. */
  readonly refusal: string;
}

export const isTs = (name: string): boolean => name.endsWith(".ts") && !name.endsWith(".test.ts") && !name.endsWith(".d.ts");
export const isGo = (name: string): boolean => name.endsWith(".go") && !name.endsWith("_test.go");

/** The runtime TypeScript of the orch package, scanned for `primitives`. */
export function orchTrees(primitives: Tree["primitives"]): Tree[] {
  return ["src", "extensions", "bin"].map((dir) => ({ root: join(repoRoot, "packages", "orch", dir), keep: isTs, primitives }));
}

function files(directory: string, keep: (name: string) => boolean): string[] {
  if (!existsSync(directory)) return [];
  const found: string[] = [];
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) found.push(...files(path, keep));
    else if (entry.isFile() && keep(entry.name)) found.push(path);
  }
  return found;
}

/** Comment lines say what code does; they hold no primitive. */
function code(source: string): string {
  return source.split("\n").filter((line) => !/^\s*(?:\/\/|\*|\/\*)/.test(line)).join("\n");
}

type Counts = Record<string, Record<string, number>>;

function countPrimitives(trees: readonly Tree[]): Counts {
  const counts: Counts = {};
  for (const tree of trees) {
    for (const file of files(tree.root, tree.keep)) {
      const source = code(readFileSync(file, "utf8"));
      const key = relative(repoRoot, file).replace(/\\/g, "/");
      for (const [name, pattern] of tree.primitives) {
        const found = source.match(pattern)?.length ?? 0;
        if (found === 0) continue;
        counts[key] ??= {};
        counts[key][name] = found;
      }
    }
  }
  return counts;
}

function isCounts(value: unknown): value is Counts {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return false;
  return Object.values(value).every((inner: unknown) =>
    typeof inner === "object" && inner !== null && !Array.isArray(inner) && Object.values(inner).every((count: unknown) => typeof count === "number"));
}

function readBaseline(path: string): Counts {
  if (!existsSync(path)) return {};
  const parsed: unknown = JSON.parse(readFileSync(path, "utf8"));
  if (!isCounts(parsed)) throw new Error(`${path} must map each file to its count of each primitive`);
  return parsed;
}

type Allowed = Record<string, Record<string, { readonly count: number; readonly reason: string }>>;

function isAllowed(value: unknown): value is Allowed {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return false;
  return Object.values(value).every((inner: unknown) =>
    typeof inner === "object" && inner !== null && !Array.isArray(inner) && Object.values(inner).every((entry: unknown) =>
      typeof entry === "object" && entry !== null && "count" in entry && typeof entry.count === "number"
      && "reason" in entry && typeof entry.reason === "string" && entry.reason.trim() !== ""));
}

/** The uses kept on purpose, as counts. */
function readAllowed(path: string): Counts {
  if (!existsSync(path)) return {};
  const parsed: unknown = JSON.parse(readFileSync(path, "utf8"));
  if (!isAllowed(parsed)) throw new Error(`${path} must map each file to each kept primitive's { count, reason }, with a reason`);
  const counts: Counts = {};
  for (const [file, inner] of Object.entries(parsed)) {
    counts[file] = Object.fromEntries(Object.entries(inner).map(([name, entry]) => [name, entry.count]));
  }
  return counts;
}

function sorted(counts: Counts): Counts {
  const out: Counts = {};
  for (const file of Object.keys(counts).sort()) {
    const inner = counts[file] ?? {};
    out[file] = Object.fromEntries(Object.keys(inner).sort().map((name) => [name, inner[name] ?? 0]));
  }
  return out;
}

const total = (counts: Counts): number => Object.values(counts).reduce((sum, inner) => sum + Object.values(inner).reduce((a, b) => a + b, 0), 0);

/** Each `[file, primitive, count]` of `counts`. */
function entries(counts: Counts): [string, string, number][] {
  return Object.entries(counts).flatMap(([file, inner]) => Object.entries(inner).map(([name, count]): [string, string, number] => [file, name, count]));
}

/** What the allowed list does not cover. */
function uncovered(found: Counts, allowed: Counts): Counts {
  const current: Counts = {};
  for (const [file, name, count] of entries(found)) {
    const left = count - (allowed[file]?.[name] ?? 0);
    if (left <= 0) continue;
    current[file] ??= {};
    current[file][name] = left;
  }
  return current;
}

/** The baseline with every entry lowered to what the code still has. */
function pruned(baseline: Counts, current: Counts): Counts {
  const next: Counts = {};
  for (const [file, name, pending] of entries(baseline)) {
    const kept = Math.min(pending, current[file]?.[name] ?? 0);
    if (kept === 0) continue;
    next[file] ??= {};
    next[file][name] = kept;
  }
  return next;
}

/** Run one counted rule over its trees and exit 1 when a use is not covered or a list is stale. */
export function checkCounts(rule: CountedRule): void {
  const allowed = readAllowed(rule.allowedPath);
  const found = countPrimitives(rule.trees);
  const stale = entries(allowed).filter(([file, name, kept]) => (found[file]?.[name] ?? 0) < kept);
  for (const [file, name, kept] of stale) console.log(`${rule.name} FAIL ${file}: ${found[file]?.[name] ?? 0} ${name}, the allowed list keeps ${kept}: the use is gone; lower or delete the entry. The kept list only shrinks.`);
  if (stale.length > 0) process.exit(1);
  const current = uncovered(found, allowed);
  const baseline = readBaseline(rule.baselinePath);
  const added = entries(current).filter(([file, name, count]) => count > (baseline[file]?.[name] ?? 0));
  let lowered = entries(baseline).filter(([file, name, pending]) => (current[file]?.[name] ?? 0) < pending);
  if (process.argv.includes("--prune") && lowered.length > 0) {
    writeFileSync(rule.baselinePath, `${JSON.stringify(sorted(pruned(baseline, current)), null, 2)}\n`);
    console.log(`${rule.name} lowered ${lowered.length} baseline entries`);
    lowered = [];
  }
  for (const [file, name, count] of added) console.log(`${rule.name} FAIL ${file}: ${count} ${name}, baseline ${baseline[file]?.[name] ?? 0}: ${rule.refusal}`);
  for (const [file, name, pending] of lowered) console.log(`${rule.name} FAIL ${file}: ${current[file]?.[name] ?? 0} ${name}, baseline ${pending}: removed; lower the baseline (--prune)`);
  if (added.length > 0 || lowered.length > 0) process.exit(1);
  console.log(`${rule.name} ok: ${total(baseline)} ${rule.uses} left to replace, ${total(allowed)} kept with a reason`);
}

#!/usr/bin/env bun
/**
 * check:timers: orch is event driven. Work starts because something happened: a write, a socket
 * event, a process exit, a directory event. Runtime code waits on a clock only where no event can
 * tell it what it waits for, in the TypeScript orch or its Go port.
 *
 * Scanned: packages/orch `src/`, `extensions/`, `bin/` and packages/orch-go `internal/`, `cmd/`,
 * tests excluded. Each file's count of each timer primitive must be covered by:
 * - `timers-allowed.json`: the timers kept on purpose. Each entry is `{ count, reason }`, and the
 *   reason names why no event can replace it.
 * - `timers-baseline.json`: the timers that existed when the check landed and are still to be
 *   replaced by events. It only shrinks: a count below it fails until the baseline is lowered
 *   (`--prune` lowers every one). Never raise an entry or add one.
 */
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, relative, resolve } from "node:path";

const repoRoot = resolve(import.meta.dirname, "..", "..", "..");
const baselinePath = join(import.meta.dirname, "..", "timers-baseline.json");
const allowedPath = join(import.meta.dirname, "..", "timers-allowed.json");

/** A tree to scan, the files in it that are runtime code, and the timer primitives of its language. */
interface Tree {
  readonly root: string;
  readonly keep: (name: string) => boolean;
  readonly primitives: readonly (readonly [string, RegExp])[];
}

const TS_PRIMITIVES: readonly (readonly [string, RegExp])[] = [
  ["setInterval", /\bsetInterval\s*\(/g],
  ["setTimeout", /\bsetTimeout\s*\(/g],
  ["sleep", /\bsleep(?:Sync|Async)?\s*\(/g],
  ["retrying", /\bretrying(?:Async)?\s*\(/g],
  ["AbortSignal.timeout", /\bAbortSignal\.timeout\s*\(/g],
  ["timers/promises", /["']node:timers\/promises["']/g],
];

const GO_PRIMITIVES: readonly (readonly [string, RegExp])[] = [
  ["time.NewTicker", /\btime\.NewTicker\s*\(/g],
  ["time.Tick", /\btime\.Tick\s*\(/g],
  ["time.After", /\btime\.After\s*\(/g],
  ["time.AfterFunc", /\btime\.AfterFunc\s*\(/g],
  ["time.NewTimer", /\btime\.NewTimer\s*\(/g],
  ["time.Sleep", /\btime\.Sleep\s*\(/g],
  ["context.WithTimeout", /\bcontext\.WithTimeout(?:Cause)?\s*\(/g],
  ["context.WithDeadline", /\bcontext\.WithDeadline(?:Cause)?\s*\(/g],
  ["sleep", /\b[sS]leep[A-Z]\w*\s*\(|\.Sleep\s*\(/g],
  ["retrying", /\bRetrying(?:Async)?\s*\(/g],
];

const isTs = (name: string): boolean => name.endsWith(".ts") && !name.endsWith(".test.ts") && !name.endsWith(".d.ts");
const isGo = (name: string): boolean => name.endsWith(".go") && !name.endsWith("_test.go");

const TREES: readonly Tree[] = [
  ...["src", "extensions", "bin"].map((dir) => ({ root: join(repoRoot, "packages", "orch", dir), keep: isTs, primitives: TS_PRIMITIVES })),
  ...["internal", "cmd"].map((dir) => ({ root: join(repoRoot, "packages", "orch-go", dir), keep: isGo, primitives: GO_PRIMITIVES })),
];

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

/** Comment lines say what code does; they hold no timer. */
function code(source: string): string {
  return source.split("\n").filter((line) => !/^\s*(?:\/\/|\*|\/\*)/.test(line)).join("\n");
}

export type Counts = Record<string, Record<string, number>>;

export function countTimers(): Counts {
  const counts: Counts = {};
  for (const tree of TREES) {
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

function readBaseline(): Counts {
  if (!existsSync(baselinePath)) return {};
  const parsed: unknown = JSON.parse(readFileSync(baselinePath, "utf8"));
  if (!isCounts(parsed)) throw new Error("timers-baseline.json must map each file to its count of each timer primitive");
  return parsed;
}

export type Allowed = Record<string, Record<string, { readonly count: number; readonly reason: string }>>;

function isAllowed(value: unknown): value is Allowed {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return false;
  return Object.values(value).every((inner: unknown) =>
    typeof inner === "object" && inner !== null && !Array.isArray(inner) && Object.values(inner).every((entry: unknown) =>
      typeof entry === "object" && entry !== null && "count" in entry && typeof entry.count === "number"
      && "reason" in entry && typeof entry.reason === "string" && entry.reason.trim() !== ""));
}

/** The timers kept on purpose, as counts. */
function readAllowed(): Counts {
  if (!existsSync(allowedPath)) return {};
  const parsed: unknown = JSON.parse(readFileSync(allowedPath, "utf8"));
  if (!isAllowed(parsed)) throw new Error("timers-allowed.json must map each file to each kept timer primitive's { count, reason }, with a reason");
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

function main(): void {
  const allowed = readAllowed();
  const found = countTimers();
  const stale: string[] = [];
  for (const [file, inner] of Object.entries(allowed)) {
    for (const [name, kept] of Object.entries(inner)) {
      const count = found[file]?.[name] ?? 0;
      if (count < kept) stale.push(`${file}: ${count} ${name}, timers-allowed.json keeps ${kept}`);
    }
  }
  for (const line of stale) console.log(`check:timers FAIL ${line}: the timer is gone; lower or delete the entry. The kept list only shrinks.`);
  if (stale.length > 0) process.exit(1);
  const current: Counts = {};
  for (const [file, inner] of Object.entries(found)) {
    for (const [name, count] of Object.entries(inner)) {
      const left = count - (allowed[file]?.[name] ?? 0);
      if (left <= 0) continue;
      current[file] ??= {};
      current[file][name] = left;
    }
  }
  const baseline = readBaseline();
  const added: string[] = [];
  const lowered: string[] = [];
  for (const [file, inner] of Object.entries(current)) {
    for (const [name, count] of Object.entries(inner)) {
      const pending = baseline[file]?.[name] ?? 0;
      if (count > pending) added.push(`${file}: ${count} ${name}, baseline ${pending}`);
    }
  }
  for (const [file, inner] of Object.entries(baseline)) {
    for (const [name, pending] of Object.entries(inner)) {
      const count = current[file]?.[name] ?? 0;
      if (count < pending) lowered.push(`${file}: ${count} ${name}, baseline ${pending}`);
    }
  }
  if (process.argv.includes("--prune") && lowered.length > 0) {
    const next: Counts = {};
    for (const [file, inner] of Object.entries(baseline)) {
      for (const [name, pending] of Object.entries(inner)) {
        const kept = Math.min(pending, current[file]?.[name] ?? 0);
        if (kept === 0) continue;
        next[file] ??= {};
        next[file][name] = kept;
      }
    }
    writeFileSync(baselinePath, `${JSON.stringify(sorted(next), null, 2)}\n`);
    console.log(`check:timers lowered ${lowered.length} baseline entries`);
    lowered.length = 0;
  }
  for (const line of added) console.log(`check:timers FAIL ${line}: orch is event driven. Start the work from the event that causes it, or, where no event exists, add it to timers-allowed.json with the reason`);
  for (const line of lowered) console.log(`check:timers FAIL ${line}: removed; lower the baseline (--prune)`);
  if (added.length > 0 || lowered.length > 0) process.exit(1);
  const left = Object.values(baseline).reduce((sum, inner) => sum + Object.values(inner).reduce((a, b) => a + b, 0), 0);
  const kept = Object.values(allowed).reduce((sum, inner) => sum + Object.values(inner).reduce((a, b) => a + b, 0), 0);
  console.log(`check:timers ok: ${left} timers left to replace, ${kept} kept with a reason`);
}

if (import.meta.main) main();

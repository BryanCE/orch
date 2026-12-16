#!/usr/bin/env bun
/**
 * check:timers: orch is event driven. Work starts because something happened: a write, a socket
 * event, a process exit, a directory event. Runtime code waits on a clock only where no event can
 * tell it what it waits for, in the TypeScript orch or its Go port.
 *
 * Scanned: packages/orch `src/`, `extensions/`, `bin/` and packages/orch-go `internal/`, `cmd/`,
 * tests excluded. `scripts/counted-check.ts` holds the rule's mechanism: `timers-allowed.json` is
 * the timers kept on purpose, each with the reason no event can replace it, and
 * `timers-baseline.json` is the timers still to be replaced by events.
 */
import { join } from "node:path";
import { checkCounts, isGo, orchTrees, repoRoot, type Tree } from "./counted-check.ts";

const TS_PRIMITIVES: Tree["primitives"] = [
  ["setInterval", /\bsetInterval\s*\(/g],
  ["setTimeout", /\bsetTimeout\s*\(/g],
  ["sleep", /\bsleep(?:Sync|Async)?\s*\(/g],
  ["retrying", /\bretrying(?:Async|Sync)?\s*\(/g],
  ["AbortSignal.timeout", /\bAbortSignal\.timeout\s*\(/g],
  ["timers/promises", /["']node:timers\/promises["']/g],
];

const GO_PRIMITIVES: Tree["primitives"] = [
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

if (import.meta.main) {
  checkCounts({
    name: "check:timers",
    uses: "timers",
    trees: [
      ...orchTrees(TS_PRIMITIVES),
      ...["internal", "cmd"].map((dir) => ({ root: join(repoRoot, "packages", "orch-go", dir), keep: isGo, primitives: GO_PRIMITIVES })),
    ],
    allowedPath: join(import.meta.dirname, "..", "timers-allowed.json"),
    baselinePath: join(import.meta.dirname, "..", "timers-baseline.json"),
    refusal: "orch is event driven. Start the work from the event that causes it, or, where no event exists, add it to timers-allowed.json with the reason",
  });
}

#!/usr/bin/env bun
/**
 * check:blocking: orchd answers every caller while it works. Runtime code never holds its thread
 * on a child process or a sleep: a command runs through `runTool`, and a wait is awaited.
 *
 * Scanned: packages/orch `src/`, `extensions/`, `bin/`, tests excluded. `scripts/counted-check.ts`
 * holds the rule's mechanism: `blocking-allowed.json` is the uses kept on purpose, each with the
 * reason orchd never runs it, and `blocking-baseline.json` is the uses still to be made asynchronous.
 */
import { join } from "node:path";
import { checkCounts, orchTrees, type Tree } from "./counted-check.ts";

const BLOCKING_PRIMITIVES: Tree["primitives"] = [
  ["execFileSync", /\bexecFileSync\s*\(/g],
  ["execSync", /\bexecSync\s*\(/g],
  ["spawnSync", /\bspawnSync\s*\(/g],
  ["sleepSync", /\bsleepSync\s*\(/g],
  ["retryingSync", /\bretryingSync\s*[<(]/g],
  ["Atomics.wait", /\bAtomics\.wait\s*\(/g],
];

if (import.meta.main) {
  checkCounts({
    name: "check:blocking",
    uses: "blocking calls",
    trees: orchTrees(BLOCKING_PRIMITIVES),
    allowedPath: join(import.meta.dirname, "..", "blocking-allowed.json"),
    baselinePath: join(import.meta.dirname, "..", "blocking-baseline.json"),
    refusal: "orchd answers every caller while it works. Run the command through runTool and await it, or, where orchd never runs this code, add it to blocking-allowed.json with the reason",
  });
}

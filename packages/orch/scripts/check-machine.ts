#!/usr/bin/env bun
/**
 * check:machine: code reads the machine through the `Machine` its root builds (`src/machine.ts`).
 * Below the root, nothing reads the wall clock, the environment or the host name for itself: it
 * takes `machine.now`, `machine.getenv`, `machine.environ` or `machine.hostname` from its caller.
 * A duration or a wait deadline uses `performance.now()`, the monotonic clock, which is no
 * machine fact.
 *
 * `machine-allowed.json` is `machineFromProcess`'s own reads. `machine-baseline.json` is the reads
 * still to be moved to the root.
 */
import { join } from "node:path";
import { checkCounts, orchTrees } from "./counted-check.ts";

if (import.meta.main) {
  checkCounts({
    name: "check:machine",
    uses: "machine reads",
    trees: orchTrees([
      ["Date.now", /\bDate\.now\s*\(/g],
      ["new Date()", /\bnew Date\(\s*\)/g],
      ["process.env", /\bprocess\.env\b/g],
      ["hostname()", /(?<![\w.])hostname\(\s*\)/g],
    ]),
    allowedPath: join(import.meta.dirname, "..", "machine-allowed.json"),
    baselinePath: join(import.meta.dirname, "..", "machine-baseline.json"),
    refusal: "read the machine through the Machine the root passes: services.machine.now(), machine.getenv(name), machine.environ(), machine.hostname()",
  });
}

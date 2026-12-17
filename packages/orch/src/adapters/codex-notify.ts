import * as path from "node:path";
import { runtimeArgv, type OrchRuntime } from "../runtime.ts";
import type { ShimScope } from "../types/core.ts";
import type { Machine } from "../machine.ts";

// Codex's notify wire format lives here, in the codex adapter family (law #2:
// one adapter module owns a foreign tool's entire wire surface). Leaf on
// purpose — imported by both the adapter's installShim() and the bundled
// extensions/codex/index.ts shim without pulling either's graph into the other.

/** Outcome of a targeted edit of the top-level `notify` key in a codex config.toml body. */
type CodexNotifyEdit =
  | { readonly status: "inserted" | "replaced"; readonly text: string }
  | { readonly status: "unchanged" }
  | { readonly status: "foreign"; readonly foreignValue: string }
  | { readonly status: "ambiguous" };

/** Built notify shim inside a package root (source: extensions/codex/index.ts); plain ESM JS any runtime can run. */
export function codexNotifyShimPath(root: string): string {
  return path.join(root, "dist", "scripts", "codex-notify.js");
}

/**
 * argv codex's `notify` config key should invoke the shim with, under the runtime
 * DECLARED in settings.json. The runtime vocabulary and the deno permission form
 * live in src/runtime.ts, which is their one definition site — claude, codex, and
 * pi all build their shim argv from it so the three can never drift apart.
 */
export function codexNotifyArgv(shim: string, runtime: OrchRuntime, scope: ShimScope, getenv: Machine["getenv"]): string[] {
  return runtimeArgv(runtime, shim, [], scope, getenv);
}

/** Whether a raw TOML `notify` value already points at the orch shim (any runtime/path form). */
function isOrchNotifyValue(value: string): boolean {
  return value.includes("codex-notify");
}

/** Whether a raw TOML `notify` value is absent/empty and therefore safe to fill in. */
function isEmptyNotifyValue(value: string): boolean {
  return value === "" || value === "[]" || value === '""' || value === "''";
}

function scanCodexNotifyLines(lines: string[]): { readonly status: "ambiguous" } | { readonly status: "ok"; readonly matchIndex: number; readonly matchValue: string } {
  let inTable = false;
  let matchIndex = -1;
  let matchValue = "";
  for (const [index, line] of lines.entries()) {
    const trimmed = line.trim();
    if (trimmed.startsWith("[")) { inTable = true; continue; }
    if (inTable || trimmed.startsWith("#")) continue;
    const value = /^notify\s*=\s*(?<value>.+)$/.exec(trimmed)?.groups?.value;
    if (value === undefined) {
      if (/^notify\s*=/.test(trimmed)) return { status: "ambiguous" };
      continue;
    }
    const candidate = value.trim();
    // Refuse malformed notify literals rather than treating them as foreign
    // (or silently inserting a second key).
    if ((candidate.startsWith("[") && !candidate.endsWith("]"))
      || (candidate.startsWith("\"") && !candidate.endsWith("\""))
      || (candidate.startsWith("'") && !candidate.endsWith("'"))) return { status: "ambiguous" };
    if (matchIndex !== -1) return { status: "ambiguous" };
    matchIndex = index;
    matchValue = candidate;
  }
  return { status: "ok", matchIndex, matchValue };
}

function replaceCodexNotifyLine(lines: readonly string[], index: number, line: string): string {
  const next = [...lines];
  next[index] = line;
  return `${next.join("\n").replace(/\n+$/, "")}\n`;
}

function insertCodexNotifyLine(lines: readonly string[], desired: string): CodexNotifyEdit {
  const firstTable = lines.findIndex((entry) => entry.trim().startsWith("["));
  const insertAt = firstTable === -1 ? lines.length : firstTable;
  const next = [...lines];
  next.splice(insertAt, 0, desired);
  return { status: "inserted", text: `${next.join("\n").replace(/\n+$/, "")}\n` };
}

/**
 * Targeted single-line edit of the top-level `notify` key (D2a): replace an
 * orch-owned value, insert into an empty/absent key, and refuse — never
 * clobber — a foreign value. This is intentionally NOT a full TOML parser
 * (Rule 8 is deleting orch's hand-rolled one): it scans line-by-line, treats
 * anything from the first `[table]` header onward as out of the top-level
 * scope, and bails with `ambiguous` on anything it cannot confidently read
 * (a duplicate top-level `notify` key), leaving the file untouched.
 */
export function editCodexNotifyConfig(raw: string, argv: readonly string[]): CodexNotifyEdit {
  const desired = `notify = ${JSON.stringify(argv)}`;
  const lines = raw.trim().length ? raw.split(/\r?\n/) : [];
  const scan = scanCodexNotifyLines(lines);
  if (scan.status === "ambiguous") return scan;
  const { matchIndex, matchValue } = scan;

  if (matchIndex === -1) return insertCodexNotifyLine(lines, desired);
  if (isEmptyNotifyValue(matchValue)) return { status: "inserted", text: replaceCodexNotifyLine(lines, matchIndex, desired) };
  if (isOrchNotifyValue(matchValue)) {
    if (matchValue === JSON.stringify(argv)) return { status: "unchanged" };
    return { status: "replaced", text: replaceCodexNotifyLine(lines, matchIndex, desired) };
  }
  return { status: "foreign", foreignValue: matchValue };
}

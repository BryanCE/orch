#!/usr/bin/env bun
import { builtinModules } from "node:module";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { ADAPTER_IDS } from "../src/types/adapter.ts";
import { BACKEND_IDS, PLEXER_IDS } from "../src/types/backend.ts";

const packageRoot = join(import.meta.dirname, "..");
const repoRoot = join(packageRoot, "..", "..");

function fail(file: string, line: number, reason: string): never {
  console.log(`check:bridge FAIL ${file}:${line} ${reason}`);
  process.exit(1);
}

/** Repo-relative, forward-slashed path — the key shape every allowlist here uses.
 * `join` yields backslashes on Windows, where this check also runs. */
function relPathOf(file: string): string {
  return file.replace(/\\/g, "/");
}

/** Every harness and every backend: the closed id sets the code itself imports, so no rule
 *  here keeps a second list. A harness with no extension directory is still a harness. */
export const ENVIRONMENT_IDS: readonly string[] = [...new Set([...ADAPTER_IDS, ...BACKEND_IDS])].sort((left, right) => left.localeCompare(right));

function alternation(ids: readonly string[]): string {
  return ids.map((id) => id.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")).join("|");
}

/** ACP wire methods belong only to src/acp/. */
export const ACP_METHOD_NAMES: readonly string[] = [
  "session/new",
  "session/load",
  "session/resume",
  "session/close",
  "session/list",
  "session/prompt",
  "session/cancel",
  "session/update",
  "session/set_mode",
  "session/set_config_option",
  "session/request_permission",
];

const ACP_METHOD_LITERAL = new RegExp(`["'\`](${alternation(ACP_METHOD_NAMES)})["'\`]`);
const ACP_MODULE_LITERAL = /["'`]@agentclientprotocol\/[^"'`]*["'`]/;

/** Keep ACP SDK imports and wire methods inside src/acp/. */
export function checkAcpScopeLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPathOf(relPath);
  if (normalizedPath.startsWith("src/acp/")) return undefined;
  if (!normalizedPath.startsWith("src/") && !normalizedPath.startsWith("extensions/")) return undefined;
  if (ACP_MODULE_LITERAL.test(line) || ACP_METHOD_LITERAL.test(line)) {
    return "ACP SDK imports and wire methods belong in src/acp/";
  }
  return undefined;
}

type LineCheck = (line: string, relPath: string) => string | undefined;

function scanDirectory(directory: string, excluded: Set<string>, check: LineCheck, recursive = false): number {
  const entries = readdirSync(directory, { withFileTypes: true }).sort((left, right) => left.name.localeCompare(right.name));
  let count = 0;
  for (const entry of entries) {
    if (entry.isDirectory() && recursive) {
      count += scanDirectory(join(directory, entry.name), excluded, check, true);
      continue;
    }
    if (!entry.isFile() || !entry.name.endsWith(".ts") || excluded.has(entry.name)) continue;
    const file = join(directory, entry.name);
    const lines = readFileSync(file, "utf8").split(/\r?\n/);
    for (let index = 0; index < lines.length; index++) {
      const reason = check(lines[index]!, relPathOf(file));
      if (reason) fail(file, index + 1, reason);
    }
    count++;
  }
  return count;
}

function scanSrcOutsideBackends(check: LineCheck): number {
  const entries = readdirSync("src", { withFileTypes: true }).sort((left, right) => left.name.localeCompare(right.name));
  let count = 0;
  for (const entry of entries) {
    if (entry.isDirectory() && entry.name === "backends") continue;
    if (entry.isDirectory()) {
      count += scanDirectory(join("src", entry.name), new Set(), check, true);
      continue;
    }
    if (!entry.isFile() || !entry.name.endsWith(".ts")) continue;
    const file = join("src", entry.name);
    const lines = readFileSync(file, "utf8").split(/\r?\n/);
    for (let index = 0; index < lines.length; index++) {
      const reason = check(lines[index]!, relPathOf(file));
      if (reason) fail(file, index + 1, reason);
    }
    count++;
  }
  return count;
}

/**
 * Recursively scan a source tree for both `.ts` and `.tsx`, skipping any
 * `node_modules`. Used by the packages boundary scan (D2.1): web components are
 * `.tsx`, and a concrete backend/adapter import can hide in one just as easily
 * as in a `.ts` server module.
 */
function scanSourceTree(directory: string, check: LineCheck, relativeDirectory = directory): number {
  const entries = readdirSync(directory, { withFileTypes: true }).sort((left, right) => left.name.localeCompare(right.name));
  let count = 0;
  for (const entry of entries) {
    if (entry.isDirectory()) {
      if (entry.name === "node_modules") continue;
      count += scanSourceTree(join(directory, entry.name), check, join(relativeDirectory, entry.name));
      continue;
    }
    if (!entry.isFile() || (!entry.name.endsWith(".ts") && !entry.name.endsWith(".tsx"))) continue;
    const file = join(directory, entry.name);
    const lines = readFileSync(file, "utf8").split(/\r?\n/);
    for (let index = 0; index < lines.length; index++) {
      const reason = check(lines[index]!, relPathOf(join(relativeDirectory, entry.name)));
      if (reason) fail(file, index + 1, reason);
    }
    count++;
  }
  return count;
}

/** Scan every `packages/<pkg>/src/**` tree. Missing `packages/` or a package
 * without `src/` is skipped, not an error (some checkouts ship core only). */
function scanPackagesSrc(check: LineCheck): number {
  let packageDirs: string[];
  try {
    packageDirs = readdirSync(join(repoRoot, "packages"), { withFileTypes: true })
      .filter((entry) => entry.isDirectory() && join(repoRoot, "packages", entry.name) !== packageRoot)
      .map((entry) => entry.name)
      .sort((left, right) => left.localeCompare(right));
  } catch {
    return 0;
  }
  let count = 0;
  for (const pkg of packageDirs) {
    const srcDir = join(repoRoot, "packages", pkg, "src");
    try {
      readdirSync(srcDir);
    } catch {
      continue;
    }
    count += scanSourceTree(srcDir, check, join("packages", pkg, "src"));
  }
  return count;
}

/**
 * The remaining presence protocol filenames. orch DEFINES these — they are core
 * vocabulary, not a third party's wire format, which is why they are not in
 * ADAPTER_WIRE_LITERALS (design D6). The compensating rule: they get exactly ONE
 * definition site. src/presence/schema.ts exports them as constants; hard-coding
 * the raw quoted string anywhere else under src/** or extensions/** is what
 * this bans.
 */
const PRESENCE_FILENAMES: readonly string[] = [
  "status.json",
  "results.jsonl",
  "outcomes.jsonl",
];

/** The one directory allowed to name a presence file literally. */
const PRESENCE_SCOPE = "src/presence";

/** The one module allowed to invoke an adapter's control strategies (D2.2). */
const DISPATCHER_MODULE = "src/control/dispatch.ts";

/** Provider/backend identity strings. Branching on these by literal in core is
 * the string-form of the `.id ===` breach the identity-branch rule bans (D2.3).
 * Derived (see ENVIRONMENT_IDS) — never a second list to forget. */
const PROVIDER_ID_ALTERNATION = alternation(ENVIRONMENT_IDS);
const IDENTITY_EQUALITY_RIGHT = new RegExp(`(?:===|!==)\\s*["'](?:${PROVIDER_ID_ALTERNATION})["']`);
const IDENTITY_EQUALITY_LEFT = new RegExp(`["'](?:${PROVIDER_ID_ALTERNATION})["']\\s*(?:===|!==)`);
const IDENTITY_FALLBACK = new RegExp(`(?:\\?\\?|\\|\\|)\\s*["'](?:${PROVIDER_ID_ALTERNATION})["']`);

/**
 * Adapter wire-format literals banned from core (src/** outside src/adapters
 * and src/backends). This is the single exhaustive place the set lives —
 * adding a new adapter's literal here is the only change a new adapter needs.
 */
const ADAPTER_WIRE_LITERALS: readonly { readonly owner: string; readonly literal: string }[] = [
  { owner: "codex", literal: "agent-turn-complete" },
  { owner: "codex", literal: "agent_turn_complete" },
  { owner: "codex", literal: "turn.completed" },
  { owner: "codex", literal: "turn-complete" },
  { owner: "codex", literal: "turn_complete" },
  { owner: "claude", literal: "session.start" },
  { owner: "claude", literal: "prompt.submit" },
  { owner: "claude", literal: "turn.complete" },
  { owner: "claude", literal: "tool.call" },
  { owner: "claude", literal: "--plugin-dir" },
  { owner: "claude", literal: "claude-mod" },
  { owner: "claude", literal: "claude-hooks" },
  { owner: "opencode", literal: "session.execution.started" },
  { owner: "opencode", literal: "session.execution.succeeded" },
  { owner: "opencode", literal: "session.execution.failed" },
  { owner: "opencode", literal: "permission.asked" },
];

function quotedLiteralPattern(literal: string): RegExp {
  const escaped = literal.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  return new RegExp(`["']${escaped}["']`);
}

/**
 * Documented core-scope exemptions, keyed by repo-relative path → the set of
 * exact (trimmed) source lines that may violate an otherwise-strict core rule.
 *
 * EMPTY, and that is the goal state. The last entry was the setup smoke test
 * (`spawnHeadlessSmokeAgent`), which re-filtered the freshly-recorded rows by
 * the headless plexer id after already spawning with `--backend headless`. The
 * comparison was redundant — the row absent from the pre-spawn set IS the agent
 * that spawn just created — so it was deleted rather than re-blessed. Rule 11:
 * branch on declared capabilities, never on an environment id. An exemption is
 * a hole in the rule; deleting the branch is always the better fix.
 *
 * Keyed by exact (trimmed) line content rather than line number: other tasks in
 * this change edit these same files concurrently, and a line-number key would
 * silently stop matching (or silently match the wrong line) on every unrelated
 * insertion/deletion above it. Add an entry ONLY with a comment justifying why
 * the site legitimately declares an id — and only after establishing the branch
 * genuinely cannot be removed.
 */
export const CORE_SCOPE_ALLOWLIST: ReadonlyMap<string, ReadonlySet<string>> = new Map();

/** Eh13: the explicit adapter-id -> herdr-kind map is the ONE sanctioned place a
 *  backend spells a harness name — it is herdr's wire vocabulary, not a branch. */
export const BACKEND_KIND_MAP_ALLOWLIST: ReadonlyMap<string, ReadonlySet<string>> = new Map([
  [
    "src/backends/herdr/index.ts",
    new Set(['pi: "pi",', 'claude: "claude",', 'codex: "codex",']),
  ],
]);

/** The outside tools orch integrates: every plexer and every harness. */
const PLEXER_NAMES: ReadonlySet<string> = new Set(PLEXER_IDS);
const HARNESS_NAMES: ReadonlySet<string> = new Set(ADAPTER_IDS);
const INTEGRATION_NAMES: ReadonlySet<string> = new Set([...PLEXER_NAMES, ...HARNESS_NAMES]);

/** The provider factories. Each lists every provider of its kind, which is its one job. */
const PROVIDER_REGISTRIES: ReadonlySet<string> = new Set([
  "src/adapters/registry.ts",
  "src/backends/registry.ts",
  "src/backends/detect.ts",
  "src/backends/hud.ts",
  "src/bridge-bundles/metadata.ts",
  "src/shared/session-env.ts",
]);

/** The two lines that spell the id sets, in the two files that own them. */
const ID_SET_DEFINITION = /^export const (?:PLEXER_IDS|ADAPTER_IDS) = \[/;
const ID_SET_FILES: ReadonlySet<string> = new Set(["src/types/backend.ts", "src/types/adapter.ts"]);

/** This repo's rule file shares a harness's name. Citing it names no harness. */
const RULE_FILE = /CLAUDE\.md/g;

/** The integration whose own code a path is: its backend or extension directory, or its adapter files. */
function integrationOwner(relPath: string): string | undefined {
  const owner = (/^(?:src\/backends|extensions)\/([^/]+)\//.exec(relPath) ?? /^src\/adapters\/([a-z]+)[.-]/.exec(relPath))?.[1];
  return owner !== undefined && INTEGRATION_NAMES.has(owner) ? owner : undefined;
}

/** Every word of a line, split at each non-alphanumeric and each camelCase step, in lower case. */
export function lineWords(line: string): string[] {
  return line.replace(RULE_FILE, "")
    .split(/[^A-Za-z0-9]+/)
    .flatMap((part) => part.split(/(?<=[a-z0-9])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])/))
    .map((word) => word.toLowerCase());
}

/**
 * An integration named outside its own code: in a literal, a key, an identifier, a type, a
 * comment or a help page. Core speaks of plexers and harnesses and reads each one's facts
 * through its port, so adding or removing an integration edits no core line.
 */
export function checkIntegrationNameLine(line: string, relPath: string): string | undefined {
  if (PROVIDER_REGISTRIES.has(relPath)) return undefined;
  if (ID_SET_FILES.has(relPath) && ID_SET_DEFINITION.test(line.trim())) return undefined;
  if (BACKEND_KIND_MAP_ALLOWLIST.get(relPath)?.has(line.trim())) return undefined;
  const forbidden = forbiddenNames(integrationOwner(relPath));
  const named = lineWords(line).find((word) => forbidden.has(word));
  return named === undefined ? undefined : `"${named}" names an integration outside its own code`;
}

/** Core may name none. A plexer's own code may name no harness, and a harness's own code no plexer. */
function forbiddenNames(owner: string | undefined): ReadonlySet<string> {
  if (owner === undefined) return INTEGRATION_NAMES;
  return PLEXER_NAMES.has(owner) ? HARNESS_NAMES : PLEXER_NAMES;
}

/** The trees an integration name may not appear in, and the file kinds read in each. */
const INTEGRATION_NAME_ROOTS: readonly { readonly directory: string; readonly extensions: readonly string[] }[] = [
  { directory: "src", extensions: [".ts"] },
  { directory: "extensions", extensions: [".ts"] },
  { directory: "bin", extensions: [".ts"] },
  { directory: "help", extensions: [".md"] },
  { directory: "skills", extensions: [".md", ".ts"] },
  { directory: "../web/src", extensions: [".ts", ".tsx"] },
];

/** Skill evals are tooling that runs a harness by name, as `scripts/` is; a web test names one
 *  to prove the page never shows it. */
const INTEGRATION_NAME_SKIPPED = /^skills\/[^/]+\/evals\/|^\.\.\/web\/src\/.*\.test\.tsx?$/;

function integrationNameFiles(directory: string, extensions: readonly string[]): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) return integrationNameFiles(path, extensions);
    return entry.isFile() && extensions.some((extension) => entry.name.endsWith(extension)) ? [relPathOf(path)] : [];
  });
}

/** Every breach in one run, so one pass lists the whole job. */
function scanIntegrationNames(): number {
  const files = INTEGRATION_NAME_ROOTS
    .flatMap(({ directory, extensions }) => integrationNameFiles(directory, extensions))
    .filter((file) => !INTEGRATION_NAME_SKIPPED.test(file));
  const breaches = files.flatMap((file) => readFileSync(file, "utf8").split(/\r?\n/).flatMap((line, index) => {
    const reason = checkIntegrationNameLine(line, file);
    return reason === undefined ? [] : [`check:bridge FAIL ${file}:${index + 1} ${reason}`];
  }));
  if (breaches.length > 0) {
    console.log(breaches.join("\n"));
    process.exit(1);
  }
  return files.length;
}

const launchEnvName = LAUNCH_ENV.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
const LAUNCH_ENV_TOKEN = new RegExp(`\\b${launchEnvName}\\b`);

export function checkLaunchEnvLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPath.replace(/\\/g, "/");
  if (normalizedPath === "src/identity/launch.ts" || normalizedPath === "extensions/claude/mod.ts") return undefined;
  if (LAUNCH_ENV_TOKEN.test(line)) {
    return "launch env may only be read in src/identity/launch.ts via LAUNCH_ENV or extensions/claude/mod.ts via $.env.get";
  }
  return undefined;
}

/** Exact backend-owned environment names in addition to the directory-derived prefix. */
const BACKEND_ENV_PREFIX_EXTRAS: ReadonlyMap<string, readonly string[]> = new Map([
  ["tmux", ["TMUX"]],
]);

function backendEnvNames(): ReadonlyMap<string, string> {
  const owners = new Map<string, string>();
  for (const backend of BACKEND_IDS) {
    const prefix = `${backend.toUpperCase()}_`;
    owners.set(prefix, backend);
    for (const extra of BACKEND_ENV_PREFIX_EXTRAS.get(backend) ?? []) owners.set(extra, backend);
    const lines = scanBackendEnvReferences(join(packageRoot, "src/backends", backend));
    for (const name of lines) if (!name.startsWith("ORCH_")) owners.set(name, backend);
  }
  return owners;
}

function scanBackendEnvReferences(directory: string): Set<string> {
  const names = new Set<string>();
  const walk = (current: string): void => {
    for (const entry of readdirSync(current, { withFileTypes: true })) {
      if (entry.isDirectory()) walk(join(current, entry.name));
      else if (entry.isFile() && entry.name.endsWith(".ts")) {
        const text = readFileSync(join(current, entry.name), "utf8");
        for (const match of text.matchAll(/process\.env(?:\.([A-Z][A-Z0-9_]*)|\[\s*["']([A-Z][A-Z0-9_]*)["']\s*\])/g)) {
          const name = match[1] ?? match[2];
          if (name) names.add(name);
        }
      }
    }
  };
  walk(directory);
  return names;
}

const BACKEND_ENV_OWNERS = backendEnvNames();

function checkBackendEnvLine(line: string, relPath: string): string | undefined {
  const backendMatch = /^src\/backends\/([^/]+)\//.exec(relPath);
  const backendOwner = backendMatch?.[1];
  for (const match of line.matchAll(/process\.env(?:\.([A-Z][A-Z0-9_]*)|\[\s*["']([A-Z][A-Z0-9_]*)["']\s*\])/g)) {
    const name = match[1] ?? match[2];
    if (!name || name.startsWith("ORCH_")) continue;
    const owner = [...BACKEND_ENV_OWNERS.entries()]
      .filter(([pattern]) => name === pattern || name.startsWith(pattern))
      .sort(([left], [right]) => right.length - left.length)[0]?.[1];
    if (!owner) continue;
    if (backendOwner === owner || relPath.startsWith("extensions/")) continue;
    return `backend-owned env ${name} is forbidden here; derive via the backend port capability, not env`;
  }
  return undefined;
}

function checkPresenceFilenameLine(line: string, relPath: string): string | undefined {
  if (relPath.startsWith(`${PRESENCE_SCOPE}/`)) return undefined;
  for (const filename of PRESENCE_FILENAMES) {
    if (quotedLiteralPattern(filename).test(line)) {
      return `presence filename ${JSON.stringify(filename)} is forbidden outside ${PRESENCE_SCOPE}/; import the constant from ${PRESENCE_SCOPE}/schema.ts`;
    }
  }
  return undefined;
}

const STATE_FILE_SCOPE_PREFIXES: readonly string[] = ["src/", "extensions/", "scripts/"];

export function checkStateFileLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPath.replace(/\\/g, "/");
  if (!STATE_FILE_SCOPE_PREFIXES.some((prefix) => normalizedPath.startsWith(prefix))) return undefined;
  if (quotedLiteralPattern("status.json").test(line)) {
    return "status.json is gone: state travels over the socket (Rule 18)";
  }
  return undefined;
}

const CARGO_TARGET_SEGMENT = /join\([^)]*["'`]target["'`]|["'`][^"'`]*\/target\//;

/** Cargo names the folder it builds into: CARGO_TARGET_DIR or a cargo config can move it. */
export function checkCargoTargetLine(line: string): string | undefined {
  if (CARGO_TARGET_SEGMENT.test(line)) return "a cargo target path is cargo's to name; call cargoTargetDir() in scripts/garm-crate.ts";
  return undefined;
}

const FS_WATCH_IMPORT = /\bimport\s*\{[^}\r\n]*\bwatch\b[^}\r\n]*\}\s*from\s*[\"']node:fs[\"']/;

export function checkFsWatchLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPath.replace(/\\/g, "/");
  if (normalizedPath === "src/settings/watch.ts") return undefined;
  if (/\b(?:fs|filesystem)\.watch\s*\(/.test(line) || FS_WATCH_IMPORT.test(line)) {
    return "fs.watch is banned outside src/settings/watch.ts (Rule 18)";
  }
  return undefined;
}

/**
 * D2.1 — a package (`packages/<pkg>/src/**`) may reach into core only through
 * the ports: registry, policy, store, config, daemon client. A concrete backend
 * implementation (`src/backends/<id>/…`) or a concrete agent adapter
 * (`src/adapters/{pi,omp,claude,codex}`) import re-couples the package to a leaf,
 * which is exactly the breach `resolveBackend`/`resolveAdapter` exist to prevent.
 * `backends/registry.ts`, `backends/backend.ts`, `adapters/registry.ts`, and the
 * parser leaves (`shared/harness.ts`, `shared/transcript.ts`) sit directly under
 * their dir (no `<id>/` subpath, not a bare harness id) and stay allowed.
 */
const CONCRETE_ADAPTER_IMPORT = new RegExp(`adapters\\/(?:${alternation(ADAPTER_IDS)})(?:\\.ts)?["']`);

export function checkPackageImportLine(line: string): string | undefined {
  if (/backends\/[\w-]+\//.test(line)) {
    return "packages must not import a concrete backend (src/backends/<id>/…); resolve via src/backends/registry.ts or the backend port";
  }
  if (CONCRETE_ADAPTER_IMPORT.test(line)) {
    return "packages must not import a concrete agent adapter (src/adapters/<id>); resolve via src/adapters/registry.ts";
  }
  return undefined;
}

/**
 * D2.2 — adapter control strategies (`adapter.message`/`adapter.answer`/
 * `adapter.setModel`) may be invoked only from the one control dispatcher
 * (`src/control/dispatch.ts`) and, of course, defined inside the adapters
 * themselves (`src/adapters/**`). Calls on the shared harness port are not
 * adapter strategies and must remain legal in `src/agent/**`.
 */
export function checkDispatcherCallLine(line: string, relPath: string): string | undefined {
  if (relPath === DISPATCHER_MODULE || relPath.startsWith("src/adapters/")) return undefined;
  if (/\b(?:adapter|resolvedAdapter)\.(?:message|answer|setModel)\s*\(/.test(line)) {
    return "adapter control strategy (.message/.answer/.setModel) may be invoked only through src/control/dispatch.ts";
  }
  return undefined;
}

/** Rule: process composition happens at a root. Only src/orch-dir.ts reads ORCH_DIR, and
 * only the roots call createServices(): the CLI (src/commands/index.ts, src/commands/setup.ts
 * for the first-run wizard), the daemon (src/daemon/server/orchd.ts), and build tooling under
 * scripts/, where every script is its own process. A harness extension composes only an orch
 * dir and a settings manager, because Services carries the store-backed model catalogue. */
const COMPOSITION_ROOTS = new Set([
  "src/commands/index.ts",
  "src/commands/setup.ts",
  "src/daemon/server/orchd.ts",
]);

function isCompositionRoot(normalizedPath: string): boolean {
  return COMPOSITION_ROOTS.has(normalizedPath) || normalizedPath.startsWith("scripts/");
}
const COMPOSITION_IMPORT = /\bimport\b[^;\n]*\b(?:loadSettings|loadSettingsOrNull|settingsLogLevel|commandLogger|orchDir)\b/;

export function checkCompositionRootLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPath.replace(/\\/g, "/");
  if (line.includes("process.env.ORCH_DIR") && normalizedPath !== "src/orch-dir.ts") {
    return "process.env.ORCH_DIR may only be read in src/orch-dir.ts; pass orchDir from the composition root";
  }
  if (/\bcreateServices\s*\(/.test(line) && !isCompositionRoot(normalizedPath)) {
    // The function declaration is the composition seam itself, not a call site.
    if (!(normalizedPath === "src/services.ts" && /\bfunction\s+createServices\s*\(/.test(line))) {
      return "createServices() may only be called from a composition root";
    }
  }
  if (COMPOSITION_IMPORT.test(line)) {
    return "legacy global composition exports must not be imported; receive composed services instead";
  }
  return undefined;
}

/** A reply address is an issued spawner key, never the governance owner token. */
const SPAWNER_REPLY_OWNER_FALLBACK = /\b(?:spawner(?:Identity\(\))?\s*\.\s*key|(?:spawner|reply)(?:Key|Address)?)\s*(?:\?\?|\|\|)\s*(?:callerOwnerToken\(\)|(?:process\.env\.)?ORCH_OWNER\b)/;

export function checkSpawnerReplyFallbackLine(line: string): string | undefined {
  if (SPAWNER_REPLY_OWNER_FALLBACK.test(line)) {
    return "spawner reply address must not fall back to an owner token; use an issued spawner key or refuse the write";
  }
  return undefined;
}

/**
 * I1 — provenance and leases are separate facts. SQL must not put a lease
 * holder (`orch_id`) in an agent's provenance (`spawned_by`), and a lease row
 * must not grow a provenance/spawner field. Keep this deliberately lexical: the
 * checker is a line rule, so an explicit table/column or row-type crossing is
 * the actionable shape it can prove without pretending to parse TypeScript.
 */
const PROVENANCE_FIELD = /\b(?:spawned_by|spawnedBy|spawner|spawnerId)\b/;
const LEASE_FIELD = /\b(?:agent_leases|orch_id|orchId|leaseHolder|lease_holder|holderId)\b/;
const LEASE_ROW_TYPE = /\b(?:interface|type|class)\s+\w*Lease\w*\b/;

export function checkLeaseProvenanceLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPath.replace(/\\/g, "/");
  const hasProvenance = PROVENANCE_FIELD.test(line);
  if (!hasProvenance) return undefined;

  // A lease table statement carrying a provenance column welds the two facts.
  if (/\bagent_leases\b/.test(line) && /(?:INSERT|UPDATE|SELECT|SET|\bCREATE TABLE\b)/i.test(line)) {
    return "lease and provenance columns must remain separate; agent_leases must not carry spawned_by or spawner";
  }

  // Any INSERT/UPDATE that mentions both a provenance field and a lease
  // holder is a direct crossing, including writes to the older spawned table.
  if (/\b(?:INSERT\s+INTO|UPDATE)\b/i.test(line) && LEASE_FIELD.test(line)) {
    return "lease and provenance columns must remain separate; do not write a lease holder into spawned_by";
  }

  // Row-module declarations are the other crossing shape: a Lease/LeaseRow
  // may only expose lease facts (agent, holder, and its validity interval).
  if (LEASE_ROW_TYPE.test(line) || (normalizedPath.endsWith("/lease-rows.ts") && /\b(?:spawned_by|spawnedBy|spawner|spawnerId)\s*[?:]/.test(line))) {
    return "lease row types must not carry provenance/spawner fields";
  }

  return undefined;
}

const IDENTITY_ISSUER_MODULES = new Set(["src/shared/agent-id.ts", "src/daemon/client/registration.ts"]);
const IDENTITY_TEMPLATE_CONSTRUCTION = /`[^`\r\n]*~[^`\r\n]*~[^`\r\n]*`/;
const IDENTITY_CONCAT_CONSTRUCTION = /(?:\+\s*["']~["']\s*\+).*(?:\+\s*["']~["']\s*\+)/;

function constructsIdentityObject(line: string): boolean {
  const match = /\bserializeIdentity\s*\(\s*\{([^}]*)\}\s*\)/.exec(line);
  if (!match) return false;
  const idExpression = /\bid\s*:\s*([^,}]+)/.exec(match[1]!)?.[1] ?? "";
  return !/\bmintAgentId\s*\(\s*\)/.test(idExpression);
}

function identityStringUsesFreshMint(line: string): boolean {
  const template = /`([^`\r\n]*)`/.exec(line)?.[1];
  if (template !== undefined) return template.split("~").at(-1)?.includes("mintAgentId(") ?? false;
  const concatenated = line.split(/["']~["']/);
  return concatenated.length >= 3 && concatenated[2]!.includes("mintAgentId(");
}

function constructsIdentityString(line: string): boolean {
  const template = /`([^`\r\n]*)`/.exec(line)?.[1];
  const isTemplateConstruction = template !== undefined
    && IDENTITY_TEMPLATE_CONSTRUCTION.test(line)
    && template.includes("${");
  if (!isTemplateConstruction && !IDENTITY_CONCAT_CONSTRUCTION.test(line)) return false;
  return !identityStringUsesFreshMint(line);
}

/**
 * Identity keys are issued, not assembled by callers. A fresh mintAgentId()
 * is the one spawn-time construction permitted outside the issuer; all other
 * object-literal and string assembly shapes are forbidden.
 */
export function checkIdentityConstructionLine(line: string, relPath: string): string | undefined {
  if (IDENTITY_ISSUER_MODULES.has(relPath)) return undefined;
  if (constructsIdentityObject(line) || constructsIdentityString(line)) {
    return "agent identities must be constructed by the identity issuer; use an issued identity rather than assembling backend/workspace/id parts";
  }
  return undefined;
}

/**
 * Registered identity-construction exemptions. Each entry is a known violation
 * kept temporarily because its caller still depends on the old selfActor shape.
 * It must remain visible here until that caller is removed; never add a broad
 * path exemption for this invariant.
 */
/**
 * Lines exempt from the identity-construction rule.
 *
 * EMPTY, and it must stay that way unless a new exemption is argued for. The one
 * entry this held exempted `selfActor()`, which minted `<backend>~<workspace>~operator`
 * — the exact welding of environment into identity that this rule forbids.
 * `selfActor()` is deleted, so the exemption outlived the code
 * it excused and was holding the rule open for nothing.
 */
export const IDENTITY_CONSTRUCTION_ALLOWLIST: ReadonlyMap<string, ReadonlySet<string>> = new Map();

/**
 * D2.4 — `src/commands/**` reads sessions through the resolved adapter's
 * `readSessionView` port surface, never by importing a per-harness parser.
 * `parseSession` is pi's parser (src/session.ts); importing or calling it in a
 * command misparses claude/codex sessions. Only the pi adapter may name it.
 */
export function checkCommandsParserLine(line: string): string | undefined {
  if (/\bparseSession\b/.test(line)) {
    return "per-harness session parser parseSession is forbidden in src/commands/; read via the resolved adapter's readSessionView port";
  }
  return undefined;
}

/**
 * I2 — environment capabilities are composed, never inferred from provider
 * identity or from the shape of a port object. Concrete backend modules own
 * their wire vocabulary and may branch on their own id; every other src module
 * must use the declared environment capabilities instead.
 */
const ENVIRONMENT_ID_ALTERNATION = alternation(ENVIRONMENT_IDS);
const ENVIRONMENT_REFERENCE = "(?:backend|backendId|plexer|plexerId|harness|harnessId|adapter|adapterId|resolvedBackend|resolvedAdapter|provider|key|identity(?:\\.key)?)";
const ENVIRONMENT_ID_EQUALITY = new RegExp(
  `(?:${ENVIRONMENT_REFERENCE})(?:\\.id)?\\s*(?:===|!==|==|!=)\\s*["'](?:${ENVIRONMENT_ID_ALTERNATION})["']|["'](?:${ENVIRONMENT_ID_ALTERNATION})["']\\s*(?:===|!==|==|!=)\\s*(?:${ENVIRONMENT_REFERENCE})(?:\\.id)?`,
);
const ENVIRONMENT_SWITCH = new RegExp(`\\bswitch\\s*\\(\\s*(?:${ENVIRONMENT_REFERENCE})(?:\\.id)?\\s*\\)`);
const ENVIRONMENT_KEY_PREFIX = new RegExp(`\\b(?:key|identity\\.key)\\s*\\.\\s*startsWith\\s*\\(\\s*["'](?:${ENVIRONMENT_ID_ALTERNATION})~`);
const METHOD_OWNER = "(?:provider|backend|adapter|resolvedBackend|resolvedAdapter)";
/**
 * Role members declared on the two ports, read FROM the ports.
 *
 * These are the names a core module may legitimately null-check: E13 made
 * composition the capability, so `if (adapter.inboxSteering)` is the prescribed
 * shape and must not trip the method-presence rule. Everything else still does.
 *
 * Derived, never hand-kept. The copy that used to stand here still named
 * `capabilities`, `createWorkspace`, `handleFor`, `pruneLogs`, `workspaces`,
 * `focusWorkspace` and `version` long after E13 deleted them — so the rule
 * exempted the exact shapes it exists to forbid. A list beside the thing it
 * describes is a second list to forget, in both directions.
 */
function portRoleMembers(): readonly string[] {
  const names = new Set<string>();
  for (const file of [join(packageRoot, "src/types/backend.ts"), join(packageRoot, "src/types/adapter.ts")]) {
    const source = readFileSync(file, "utf8");
    // A composed role is a member whose TYPE is a Role or a Strategy — `readonly
    // paneHost: PaneHostRole<Handle> | null`, `readonly thinking: ThinkingStrategy
    // | null`. Matching on the type, not on the interface
    // name, survives the port being renamed or split, and deliberately does NOT
    // exempt plain nullable data (`readonly paneCount: number | null`), which is
    // not a capability and must never be null-checked as one.
    for (const member of source.matchAll(/^\s*readonly\s+([A-Za-z_$][\w$]*)\s*:\s*[^;]*[A-Za-z](?:Role|Strategy)\b[^;]*;/gm)) {
      names.add(member[1]!);
    }
  }
  // The adapter port's declared-optional fields are an absence the core reads
  // directly too. Scoped to that interface: an optional field on a REQUEST type
  // is not a capability, and exempting those would gut the rule.
  const adapter = readFileSync(join(packageRoot, "src/types/adapter.ts"), "utf8");
  const port = /^export interface AgentAdapter\b[^{]*\{([\s\S]*?)^\}/m.exec(adapter)?.[1] ?? "";
  for (const member of port.matchAll(/^\s*readonly\s+([A-Za-z_$][\w$]*)\s*\?\s*:/gm)) names.add(member[1]!);
  if (names.size === 0) throw new Error("check-bridge: found no role members on the ports - the port shape changed under this rule");
  names.add("id");
  return [...names];
}

export const ENVIRONMENT_ROLE_NAMES: readonly string[] = portRoleMembers();
/** Grouped, so the `\b` that follows binds to EVERY role and not just the last
 *  one. Ungrouped, a role that prefixes a plain data field (`placement` inside
 *  `placementCount`) exempted that field from the rule. */
const ENVIRONMENT_ROLE_ALTERNATION = `(?:${ENVIRONMENT_ROLE_NAMES.join("|")})`;
/**
 * Scoped to METHOD_OWNER, exactly like the three patterns below it. E13 forbids
 * asking a PORT whether it has a method; `typeof value.fn === "function"` on a
 * genuinely `unknown` value from a foreign API is a type guard narrowing data,
 * which is the only way to read an `unknown` safely and never a capability
 * negotiation. Unscoped, this pattern would flag those guards and force a
 * directory exemption, which would then hide every real breach in that directory.
 */
const METHOD_TYPEOF = new RegExp(`\\btypeof\\s+${METHOD_OWNER}(?:\\.[A-Za-z_$][\\w$]*)+\\s*(?:===|!==|==|!=)\\s*["']function["']`);
const METHOD_IN = new RegExp(`["'][^"']+["']\\s+in\\s+${METHOD_OWNER}\\b`);
const METHOD_PROPERTY_CONDITION = new RegExp(
  `\\b(?:if|while)\\s*\\([^)]*\\b${METHOD_OWNER}\\.(?!${ENVIRONMENT_ROLE_ALTERNATION}\\b)[A-Za-z_$][\\w$]*\\b(?!\\s*(?:\\?\\.)?\\s*\\()(?!\\s*\\.)`,
);
const OPTIONAL_METHOD_CONDITION = new RegExp(
  `\\b(?:if|while)\\s*\\([^)]*\\b${METHOD_OWNER}\\.(?!${ENVIRONMENT_ROLE_ALTERNATION}\\b)[A-Za-z_$][\\w$]*\\?\\.\\s*\\(`,
);

export function checkEnvironmentCapabilityLine(line: string, relPath: string): string | undefined {
  const normalizedPath = relPath.replace(/\\/g, "/");
  // Only a CONCRETE plexer directory owns its own wire vocabulary. No other path
  // is exempt: a path exemption never fails, so nothing tells you it stopped being needed.
  if (/^src\/backends\/[^/]+\//.test(normalizedPath)) return undefined;

  if (ENVIRONMENT_ID_EQUALITY.test(line) || ENVIRONMENT_SWITCH.test(line) || ENVIRONMENT_KEY_PREFIX.test(line)) {
    return "environment identity branching is forbidden outside concrete backends; branch on declared capabilities instead";
  }
  if (METHOD_TYPEOF.test(line) || METHOD_IN.test(line) || METHOD_PROPERTY_CONDITION.test(line) || OPTIONAL_METHOD_CONDITION.test(line)) {
    return "method-presence capability checks are forbidden; read the composed environment capability instead";
  }
  return undefined;
}

const CORE_ADAPTER_IMPORT = new RegExp(`from\\s+["'][^"']*\\/(?:${alternation(ADAPTER_IDS)})(?:\\.ts)?["']`);
const CORE_WORKTREE_PROVIDER_IMPORT = /from\s+["'][^"']*worktrees\/(?:git|worktrunk)(?:\.ts)?["']/;
const CORE_BACKEND_IMPORT = new RegExp(`from\\s+["'][^"']*backends\\/(?:${alternation(BACKEND_IDS)})\\/`);

export function checkCoreScopeLine(line: string, relPath: string): string | undefined {
  const stateFileViolation = checkStateFileLine(line, relPath);
  if (stateFileViolation) return stateFileViolation;
  const fsWatchViolation = checkFsWatchLine(line, relPath);
  if (fsWatchViolation) return fsWatchViolation;
  const backendEnvViolation = checkBackendEnvLine(line, relPath);
  if (backendEnvViolation) return backendEnvViolation;
  const presenceViolation = checkPresenceFilenameLine(line, relPath);
  if (presenceViolation) return presenceViolation;
  if (CORE_ADAPTER_IMPORT.test(line)) {
    return "concrete adapter imports are forbidden in core; resolve via src/adapters/registry.ts";
  }
  if (CORE_WORKTREE_PROVIDER_IMPORT.test(line)) {
    return "concrete worktree provider imports are forbidden in core; resolve via src/worktrees/registry.ts";
  }
  if (CORE_BACKEND_IMPORT.test(line)) {
    return "concrete backend imports are forbidden in core; resolve via src/backends/registry.ts";
  }
  if (/\b(?:adapter|backend)\.id\s*(?:===|!==)/.test(line)) {
    return "adapter/backend identity branching is forbidden in core; branch on declared capabilities instead";
  }
  // D2.3 — string-form of the same identity branch: `x === "pi"`, `"headless" !== x`,
  // and `x ?? "pi"` / `x || "pi"` default-adapter fallbacks (the pi-default bug D5 removed).
  if (IDENTITY_EQUALITY_RIGHT.test(line) || IDENTITY_EQUALITY_LEFT.test(line) || IDENTITY_FALLBACK.test(line)) {
    return "string-form provider/backend identity branch is forbidden in core; branch on declared capabilities and resolve via the registry";
  }
  for (const { owner, literal } of ADAPTER_WIRE_LITERALS) {
    if (quotedLiteralPattern(literal).test(line)) {
      return `${owner} adapter wire literal ${JSON.stringify(literal)} is forbidden in core; keep it inside src/adapters/${owner}.ts`;
    }
  }
  return undefined;
}

/** Recursively scan src/** for port-boundary violations, excluding the adapter/backend port dirs. */
function scanCoreScope(): number {
  let count = 0;
  function walk(directory: string, relPath: string): void {
    const entries = readdirSync(directory, { withFileTypes: true }).sort((left, right) => left.name.localeCompare(right.name));
    for (const entry of entries) {
      if (directory === "src" && (entry.name === "adapters" || entry.name === "backends")) continue;
      const entryRelPath = `${relPath}/${entry.name}`;
      if (entry.isDirectory()) {
        walk(join(directory, entry.name), entryRelPath);
        continue;
      }
      if (!entry.isFile() || !entry.name.endsWith(".ts")) continue;
      const file = join(directory, entry.name);
      const allowed = CORE_SCOPE_ALLOWLIST.get(entryRelPath);
      const lines = readFileSync(file, "utf8").split(/\r?\n/);
      for (let index = 0; index < lines.length; index++) {
        if (allowed?.has(lines[index]!.trim())) continue;
        const reason = checkCoreScopeLine(lines[index]!, entryRelPath);
        if (reason) fail(file, index + 1, reason);
      }
      count++;
    }
  }
  walk("src", "src");
  return count;
}

export type BundleFileReader = (file: string) => string | undefined;

export function bundleEntries(scripts: Readonly<Record<string, string>>): string[] {
  return Object.entries(scripts)
    .filter(([name]) => name.startsWith("build:"))
    .flatMap(([, script]) => [...script.matchAll(/\bbun\s+build\s+([^\s]+\.ts)\b/g)].map((match) => match[1]!));
}

function bundleImportSpecifiers(source: string): string[] {
  const specs: string[] = [];
  const pattern = /^\s*(import|export)\s+(?!type\b)(?:[^;]*?\s+from\s+)?["']([^"']+)["']\s*;?/gm;
  for (const match of source.matchAll(pattern)) {
    const clause = /^(?:\s*)(?:import|export)\s*\{([^}]+)\}/.exec(match[0])?.[1];
    if (clause?.split(",").filter((name) => name.trim() !== "").every((name) => /^\s*type\s+/.test(name)) === true) continue;
    specs.push(match[2]!);
  }
  return specs;
}

function resolveBundleImport(from: string, specifier: string): string | undefined {
  if (specifier.startsWith("orch/core/")) return resolve(packageRoot, "src", specifier.slice("orch/core/".length));
  if (!specifier.startsWith(".")) return undefined;
  return resolve(dirname(from), specifier);
}

function sourceFile(file: string, readFile: BundleFileReader): string | undefined {
  for (const candidate of [file, `${file}.ts`, join(file, "index.ts")]) {
    const contents = readFile(candidate);
    if (contents !== undefined) return candidate;
  }
  return undefined;
}

function walkBundleImports(entry: string, readFile: BundleFileReader, visit: (file: string, specifier: string, chain: string[]) => boolean): void {
  const absoluteEntry = resolve(packageRoot, entry);
  const foundEntry = sourceFile(absoluteEntry, readFile);
  if (!foundEntry) return;
  const parent = new Map<string, string | undefined>([[foundEntry, undefined]]);
  const queue = [foundEntry];
  while (queue.length > 0) {
    const file = queue.shift()!;
    const source = readFile(file);
    if (source === undefined) continue;
    for (const specifier of bundleImportSpecifiers(source)) {
      const chain = [file];
      for (let at = parent.get(file); at; at = parent.get(at)) chain.unshift(at);
      if (!visit(file, specifier, chain)) continue;
      const target = resolveBundleImport(file, specifier);
      const resolvedTarget = target && sourceFile(target, readFile);
      if (!resolvedTarget || parent.has(resolvedTarget)) continue;
      parent.set(resolvedTarget, file);
      queue.push(resolvedTarget);
    }
  }
}

export function findStoreImportChains(entry: string, readFile: BundleFileReader): string[][] {
  const chains: string[][] = [];
  walkBundleImports(entry, readFile, (file, specifier, chain) => {
    const target = resolveBundleImport(file, specifier);
    const resolvedTarget = target && sourceFile(target, readFile);
    if (!resolvedTarget || !/[/\\]src[/\\](?:store|db)[/\\]/.test(resolvedTarget)) return true;
    chains.push([...chain, resolvedTarget].map((path) => relative(packageRoot, path).replace(/\\/g, "/")));
    return false;
  });
  return chains;
}

export const MOD_ENTRIES = ["extensions/claude/mod.ts"] as const;

export function findModImportBreaches(entry: string, readFile: BundleFileReader): string[] {
  const messages = new Set<string>();
  walkBundleImports(entry, readFile, (file, specifier) => {
    if (resolveBundleImport(file, specifier)) return true;
    if (!specifier.startsWith("node:") && !builtinModules.includes(specifier)) return false;
    messages.add(`${entry} reaches ${specifier} through ${relative(packageRoot, file).replace(/\\/g, "/")}: a mod has no Node API`);
    return false;
  });
  return [...messages];
}

function checkModBoundary(): void {
  const breaches = MOD_ENTRIES.flatMap((entry) => findModImportBreaches(entry, (file) => existsSync(file) ? readFileSync(file, "utf8") : undefined));
  if (breaches.length > 0) throw new Error(breaches.join("\n"));
}

function isStringRecord(value: unknown): value is Record<string, string> {
  return typeof value === "object" && value !== null && Object.values(value).every((item) => typeof item === "string");
}

function checkBundleStoreBoundary(): void {
  const parsed: unknown = JSON.parse(readFileSync(join(packageRoot, "package.json"), "utf8"));
  if (typeof parsed !== "object" || parsed === null || !("scripts" in parsed) || !isStringRecord(parsed.scripts)) {
    throw new Error("check-bridge: package.json has no scripts object");
  }
  const entries = bundleEntries(parsed.scripts).filter((entry) => entry.startsWith("extensions/"));
  const violations = entries.flatMap((entry) => findStoreImportChains(entry, (file) => {
    if (!existsSync(file)) return undefined;
    return readFileSync(file, "utf8");
  }).map((chain) => `${entry}: ${chain.join(" -> ")}`));
  if (violations.length > 0) throw new Error(`check:bridge FAIL harness bundles reach the store:\n${violations.join("\n")}`);
}

function runAllChecks(): void {
  /**
   * The presence filenames have exactly one definition site: src/presence/schema.ts.
   * Every other file under src/ and every harness artifact under extensions/
   * imports the constants, so a raw quoted occurrence anywhere else is a second
   * definition and fails this check.
   */
  const bridgeSourceFiles = scanSrcOutsideBackends((line, relPath) => {
    const compositionRootViolation = checkCompositionRootLine(line, relPath);
    if (compositionRootViolation) return compositionRootViolation;
    const launchEnvViolation = checkLaunchEnvLine(line, relPath);
    if (launchEnvViolation) return launchEnvViolation;
    const environmentCapabilityViolation = checkEnvironmentCapabilityLine(line, relPath);
    if (environmentCapabilityViolation) {
      const allowed = CORE_SCOPE_ALLOWLIST.get(relPath);
      if (!allowed?.has(line.trim())) return environmentCapabilityViolation;
    }
    const stateFileViolation = checkStateFileLine(line, relPath);
    if (stateFileViolation) return stateFileViolation;
    const fsWatchViolation = checkFsWatchLine(line, relPath);
    if (fsWatchViolation) return fsWatchViolation;
    const backendEnvViolation = checkBackendEnvLine(line, relPath);
    if (backendEnvViolation) return backendEnvViolation;
    if (/backends\/[\w-]+\//.test(line)) return "backend subpath imports are forbidden outside backends (boundary modules live directly under backends/)";
    return undefined;
  });

  const extensionFiles = scanDirectory("extensions", new Set(), (line, relPath) => {
    const compositionRootViolation = checkCompositionRootLine(line, relPath);
    if (compositionRootViolation) return compositionRootViolation;
    const launchEnvViolation = checkLaunchEnvLine(line, relPath);
    if (launchEnvViolation) return launchEnvViolation;
    const stateFileViolation = checkStateFileLine(line, relPath);
    if (stateFileViolation) return stateFileViolation;
    const fsWatchViolation = checkFsWatchLine(line, relPath);
    if (fsWatchViolation) return fsWatchViolation;
    // A harness extension is per-HARNESS code (Rule 10), never per-plexer, so
    // the identity-branch rule applies here whole: nothing under extensions/ may
    // branch on a plexer id or ask a port whether it has a method. Deliberately
    // no `extensions/<harness>/` self-exemption to mirror the backends one: the
    // tree needs none, and an exemption nothing exercises hides every real breach.
    const environmentCapabilityViolation = checkEnvironmentCapabilityLine(line, relPath);
    if (environmentCapabilityViolation) return environmentCapabilityViolation;
    const presenceViolation = checkPresenceFilenameLine(line, relPath);
    if (presenceViolation) return presenceViolation;
    if (/backends\/[\w-]+\//.test(line)) return "backend subpath imports are forbidden in extensions (boundary modules live directly under backends/)";
    return undefined;
    // Recursive: each harness owns extensions/<harness>/, so every file is one level down.
  }, true);

  const scriptFiles = scanDirectory("scripts", new Set(["check-bridge.ts"]), (line, relPath) => {
    const compositionRootViolation = checkCompositionRootLine(line, relPath);
    if (compositionRootViolation) return compositionRootViolation;
    const launchEnvViolation = checkLaunchEnvLine(line, relPath);
    if (launchEnvViolation) return launchEnvViolation;
    const stateFileViolation = checkStateFileLine(line, relPath);
    if (stateFileViolation) return stateFileViolation;
    const fsWatchViolation = checkFsWatchLine(line, relPath);
    if (fsWatchViolation) return fsWatchViolation;
    if (line.includes("HERDR_PANE_ID")) return "HERDR_PANE_ID is forbidden in scripts";
    if (line.includes("TMUX_PANE")) return "TMUX_PANE is forbidden in scripts";
    if (/process\.env\.HERDR(?!_ENV\b|_SOCKET_PATH\b)/.test(line)) return "process.env.HERDR is forbidden in scripts";
    if (line.includes("process.env.TMUX")) return "process.env.TMUX is forbidden in scripts";
    return checkCargoTargetLine(line);
  }, true);

  const adapterFiles = scanDirectory("src/adapters", new Set(["adapter.ts"]), (line, relPath) => {
    const launchEnvViolation = checkLaunchEnvLine(line, relPath);
    if (launchEnvViolation) return launchEnvViolation;
    const stateFileViolation = checkStateFileLine(line, relPath);
    if (stateFileViolation) return stateFileViolation;
    const fsWatchViolation = checkFsWatchLine(line, relPath);
    if (fsWatchViolation) return fsWatchViolation;
    const presenceViolation = checkPresenceFilenameLine(line, relPath);
    if (presenceViolation) return presenceViolation;
    if (line.includes("HERDR_PANE_ID")) return "HERDR_PANE_ID is forbidden in agent adapters";
    if (line.includes("TMUX_PANE")) return "TMUX_PANE is forbidden in agent adapters";
    if (line.includes("process.env.HERDR")) return "process.env.HERDR is forbidden in agent adapters";
    if (line.includes("process.env.TMUX")) return "process.env.TMUX is forbidden in agent adapters";
    if (line.includes('from "../backends/')) return "backend imports are forbidden in agent adapters";
    if (line.includes("from '../backends/")) return "backend imports are forbidden in agent adapters";
    return undefined;
  });

  const backendFiles = scanDirectory("src/backends", new Set(), (line, relPath) => {
    const compositionRootViolation = checkCompositionRootLine(line, relPath);
    if (compositionRootViolation) return compositionRootViolation;
    const launchEnvViolation = checkLaunchEnvLine(line, relPath);
    if (launchEnvViolation) return launchEnvViolation;
    const stateFileViolation = checkStateFileLine(line, relPath);
    if (stateFileViolation) return stateFileViolation;
    const fsWatchViolation = checkFsWatchLine(line, relPath);
    if (fsWatchViolation) return fsWatchViolation;
    const environmentCapabilityViolation = checkEnvironmentCapabilityLine(line, relPath);
    if (environmentCapabilityViolation) return environmentCapabilityViolation;
    const backendEnvViolation = checkBackendEnvLine(line, relPath);
    if (backendEnvViolation) return backendEnvViolation;
    const presenceViolation = checkPresenceFilenameLine(line, relPath);
    if (presenceViolation) return presenceViolation;
    if (new RegExp(`from\\s+["']\\.\\.\\/adapters\\/(?:${alternation(ADAPTER_IDS)})\\.ts["']`).test(line)) {
      return "agent adapter imports are forbidden in backends";
    }
    return undefined;
  }, true);

  const coreScopeFiles = scanCoreScope();
  const integrationNameFiles = scanIntegrationNames();
  // Rule 11's "Why" is a renderer that printed a plexer coordinate as a name and
  // bucketed every detached agent under `local`. A package is core's consumer,
  // not a concrete plexer, so the identity-branch rule governs it exactly as it
  // governs src/**: adding an environment must edit zero renderers.
  const packageFiles = scanPackagesSrc((line, relPath) => {
    const environmentCapabilityViolation = checkEnvironmentCapabilityLine(line, relPath);
    if (environmentCapabilityViolation) return environmentCapabilityViolation;
    return checkPackageImportLine(line);
  });
  const dispatcherScopeFiles = scanDirectory("src", new Set(), checkDispatcherCallLine, true);
  const spawnerReplyFiles = scanDirectory("src", new Set(), checkSpawnerReplyFallbackLine, true);
  const identityConstructionFiles = scanDirectory("src", new Set(), (line, relPath) => {
    if (IDENTITY_CONSTRUCTION_ALLOWLIST.get(relPath)?.has(line.trim())) return undefined;
    return checkIdentityConstructionLine(line, relPath);
  }, true);
  const commandParserFiles = scanDirectory("src/commands", new Set(), checkCommandsParserLine, true);
  const leaseProvenanceFiles = scanDirectory("src/store", new Set(), checkLeaseProvenanceLine, true);
  const acpScopeFiles = scanSourceTree("src", checkAcpScopeLine) + scanSourceTree("extensions", checkAcpScopeLine);

  const scanned =
    bridgeSourceFiles + extensionFiles + scriptFiles + adapterFiles + backendFiles +
    coreScopeFiles + integrationNameFiles + packageFiles + dispatcherScopeFiles + spawnerReplyFiles +
    identityConstructionFiles + commandParserFiles + leaseProvenanceFiles + acpScopeFiles;
  checkModBoundary();
  checkBundleStoreBoundary();
  console.log(`check:bridge OK (${scanned} files scanned)`);
}

if (import.meta.main) runAllChecks();

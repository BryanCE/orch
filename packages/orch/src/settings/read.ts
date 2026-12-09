import * as filesystem from "node:fs";
import { z } from "zod";
// settings.ts is a leaf module imported during almost every module graph's init
// (notify.ts → settings.ts among others). It must never import the provider
// registries — they evaluate every concrete adapter/backend, re-entering this
// graph mid-initialization. The closed id sets live in the pure port modules.
import { ADAPTER_IDS } from "../types/adapter.ts";
import { BACKEND_IDS } from "../types/backend.ts";
import { ORCH_RUNTIMES, type OrchRuntime } from "../runtimes.ts";
import { errnoCode, errorMessage, isRecord, valueAtPath } from "../util.ts";
import { isLogLevel } from "../log.ts";
import { splitThinkingSuffix } from "../policy/thinking.ts";
import type { AdapterId } from "../types/adapter.ts";
import { SCHEMA_VERSION_KEY, SETTINGS_DEFAULTS, SETTINGS_SCHEMA, type SettingsFile, settingsPath } from "./schema.ts";
import { checkSettingsKeys, type UnknownKey } from "./unknown-keys.ts";
import type { InstallSettings, OrchSettings, SettingSource } from "../types/settings.ts";
import type { LogLevel, OrchDir } from "../types/core.ts";

/** Describe a rejected provider id so the operator sees the value and the closed set,
 *  never a raw enum dump. `enabled.adapters[0]` and `defaults.adapter` both name one adapter. */
function unknownProviderId(root: unknown, path: readonly PropertyKey[]):
  { noun: string; at: string; found: unknown; supported: readonly string[] } | null {
  const supported = { adapter: ADAPTER_IDS, adapters: ADAPTER_IDS, backend: BACKEND_IDS, backends: BACKEND_IDS };
  const key = String(path[1] ?? "");
  if (!Object.hasOwn(supported, key)) return null;
  const supportedIds = key === "adapter" || key === "adapters"
    ? supported.adapter
    : key === "backend" || key === "backends"
      ? supported.backend
      : undefined;
  if (supportedIds === undefined) return null;
  return {
    noun: key.replace(/s$/, ""),
    at: path.join("."),
    found: valueAtPath(root, path),
    supported: supportedIds,
  };
}

/** Plain guidance naming the file, what is wrong, and the exact command that fixes it.
 *  A raw zod issue dump never reaches the operator. */
function invalidSettingsError(file: string, parsed: unknown, error: z.ZodError): Error {
  const root = isRecord(parsed) ? parsed : null;
  if (error.issues.some((issue) => issue.path[0] === SCHEMA_VERSION_KEY)) {
    return new Error(`${file}: this settings file was written by an older orch (schemaVersion ${JSON.stringify(root?.schemaVersion)}; this orch reads ${SETTINGS_SCHEMA}) and cannot be read.\nRun: orch setup`);
  }
  // The runtime is declared, never inferred: there is deliberately no default-on-read.
  if (error.issues.some((issue) => issue.path[0] === "runtime")) {
    const found = root?.runtime;
    const problem = found === undefined
      ? `has no top-level "runtime" key, so orch does not know which JS runtime to run its harness shims under`
      : `declares runtime ${JSON.stringify(found)}, which is not a runtime orch supports`;
    return new Error(`${file}: ${problem}. Accepted values: ${ORCH_RUNTIMES.join(", ")}.\nRun: orch setup`);
  }
  const provider = error.issues.map((issue) => unknownProviderId(root, issue.path)).find(Boolean);
  if (provider) {
    return new Error(`${file}: ${provider.at}: unknown ${provider.noun} ${JSON.stringify(provider.found)} - supported ${provider.noun}s: ${provider.supported.join(", ")}\nRun: orch setup`);
  }
  return new Error(`${file}: this settings file has invalid values:\n${z.prettifyError(error)}\nFix those keys by hand, or re-record the file with: orch setup`);
}

/** The declared settings, and the keys another build wrote that this build keeps but ignores. */
export interface ParsedSettings {
  readonly settings: SettingsFile;
  readonly ignored: readonly UnknownKey[];
}

/** Validate a raw settings root. `file` is only used in messages. Throws on a bad value or a misspelled key. */
export function parseSettingsRoot(raw: unknown, file: string): ParsedSettings {
  const { result, typos, ignored } = checkSettingsKeys(raw);
  if (!result.success) throw invalidSettingsError(file, raw, result.error);
  if (typos.length) {
    const named = typos.map((typo) => `${typo.key.at.join(".")} (did you mean ${typo.meant}?)`).join(", ");
    throw new Error(`${file}: not a settings key: ${named}\nFix the key by hand, or run: orch settings`);
  }
  return { settings: result.data, ignored };
}

/** Parse and validate settings text. `file` is only used in messages. Throws loudly on any defect. */
export function parseSettingsText(text: string, file: string): ParsedSettings {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch (error: unknown) {
    throw new Error(`${file}: expected valid JSON, found ${errorMessage(error)}`);
  }
  return parseSettingsRoot(parsed, file);
}

/** Parse and schema-validate `settings.json`, or null when the file is absent. Throws loudly on any defect. */
export function readSettingsFile(file: string): SettingsFile | null {
  let text: string;
  try {
    text = filesystem.readFileSync(file, "utf8");
  } catch (error: unknown) {
    if (errnoCode(error) === "ENOENT") return null;
    throw error;
  }
  return parseSettingsText(text, file).settings;
}

/** Move an unreadable `settings.json` aside so `orch setup` can re-record from scratch, and
 * return the backup path; null when the file is absent or already readable. Pre-publish, a file
 * from an older schema is malformed data rather than something to migrate (Rule 8) — setup reaps
 * it. This is the ONE place that does so, and it is never reached by an ordinary command. */
export function reapUnreadableSettings(orchDir: OrchDir, suffix = "invalid"): string | null {
  const file = settingsPath(orchDir);
  if (!filesystem.existsSync(file)) return null;
  try {
    readSettingsFile(file);
    return null;
  } catch {
    const backup = `${file}.${suffix}`;
    filesystem.rmSync(backup, { force: true });
    filesystem.renameSync(file, backup);
    return backup;
  }
}

/** Reject defaults outside the enabled sets — composition validation the pure schema can't do.
 *  Unknown ids never reach here: the schema's enums are the closed provider sets. */
export function requireEnabledComposition(file: string, root: SettingsFile): void {
  const enabled = root.enabled ?? { adapters: [], backends: [] };
  const adapter = root.defaults?.adapter;
  if (adapter !== undefined && !enabled.adapters.includes(adapter)) {
    throw new Error(`${file}: defaults.adapter: "${adapter}" is not an enabled adapter - enabled: ${enabled.adapters.join(", ") || "(none)"}; re-run orch setup`);
  }
  const backend = root.defaults?.backend;
  if (backend !== undefined && !enabled.backends.includes(backend)) {
    throw new Error(`${file}: defaults.backend: "${backend}" is not an enabled backend - enabled: ${enabled.backends.join(", ") || "(none)"}; re-run orch setup`);
  }
}

/** The sections whose stored fields lie over their defaults, and nothing more. */
type MergedSection = keyof typeof SETTINGS_DEFAULTS & keyof SettingsFile;

/** Section `key`: its defaults, with the stored fields over them. An absent field takes its
 *  default; a stored field wins, null included, because a stored null is the user's own choice. */
function merged<K extends MergedSection>(root: Partial<SettingsFile>, key: K) {
  return { ...SETTINGS_DEFAULTS[key], ...root[key] };
}

/** Fill every settings section that has a built-in value, preserving user entries. */
export function settingsValues(root: Partial<SettingsFile>): Omit<OrchSettings, "runtime" | "enabled"> {
  return {
    defaults: {
      models: {},
      ...merged(root, "defaults"),
      forms: { ...SETTINGS_DEFAULTS.defaults.forms, ...root.defaults?.forms },
      extensions: { ...SETTINGS_DEFAULTS.defaults.extensions, ...root.defaults?.extensions },
    },
    fleet: { max_agents_total: undefined, max_agents_per_space: {}, ...merged(root, "fleet") },
    mail: merged(root, "mail"),
    models: { allowed: root.models?.allowed ?? {}, preferred: root.models?.preferred ?? {} },
    workers: { allow_tools: [], verify_commands: [], ...merged(root, "workers") },
    orchs: merged(root, "orchs"),
    agents: merged(root, "agents"),
    queue: merged(root, "queue"),
    retention: merged(root, "retention"),
    lock: merged(root, "lock"),
    questions: merged(root, "questions"),
    monitor: merged(root, "monitor"),
    monitor_tool: merged(root, "monitor_tool"),
    logging: merged(root, "logging"),
    timeouts: merged(root, "timeouts"),
    servers: merged(root, "servers"),
    notify: root.notify ?? [],
    notification: merged(root, "notification"),
    locked_commands: merged(root, "locked_commands"),
    gated_commands: root.gated_commands ?? SETTINGS_DEFAULTS.gated_commands,
    denied_commands: merged(root, "denied_commands"),
    settings_file: merged(root, "settings_file"),
    project: merged(root, "project"),
    hosts: root.hosts ?? {},
    links: merged(root, "links"),
    spaces: root.spaces ?? {},
    daemon: merged(root, "daemon"),
    pty: merged(root, "pty"),
    attach: merged(root, "attach"),
    doctor: merged(root, "doctor"),
    grants: merged(root, "grants"),
    update: merged(root, "update"),
    tiling: merged(root, "tiling"),
    worktrees: merged(root, "worktrees"),
    counts: merged(root, "counts"),
    council: merged(root, "council"),
    skills: merged(root, "skills"),
  };
}

/** A validated file root to the fully-populated settings every reader uses. */
export function settingsFromFile(file: string, root: SettingsFile): OrchSettings {
  requireEnabledComposition(file, root);
  return {
    runtime: root.runtime,
    enabled: { adapters: root.enabled?.adapters ?? [], backends: root.enabled?.backends ?? [] },
    ...settingsValues(root),
  };
}

/** Message shown when settings.json is absent. */
export function absentSettingsMessage(file: string): string {
  return `${file} does not exist - orch has no built-in settings and does nothing by default.\nRun: orch setup`;
}

/** The declared JS runtime for this install. The ONE read of the runtime key — nothing
 * anywhere DERIVES this value from PATH, from `process.execPath`, or from an adapter's own
 * list. `src/daemon/server/doctor/runtime.ts` does detect the runtime actually executing orch, which is
 * not the same thing: it establishes reality in order to compare it against this
 * declaration. Detecting-to-verify is the point of the key; detecting-to-default would
 * defeat it, because a value inferred from reality can never disagree with reality. */
export function declaredRuntime(settings: OrchSettings): OrchRuntime {
  return settings.runtime;
}
function hasFallbackShape<T>(value: unknown, fallback: T): value is T {
  if (typeof fallback === "number") return typeof value === "number";
  if (typeof fallback === "boolean") return typeof value === "boolean";
  if (typeof fallback === "string") return typeof value === "string";
  if (Array.isArray(fallback)) return Array.isArray(value);
  return isRecord(fallback) && isRecord(value);
}

/** Resolve a setting with its winning source. The ONE precedence order: flag, then the project
 *  file, then the install file, then the default. `resolveSetting` delegates here so the two
 *  can never drift. A value of the wrong shape is skipped. */
export function resolveWithSource<T>(opts: { flag?: T; project?: unknown; install?: unknown; fallback: T }): { value: T; source: SettingSource } {
  if (opts.flag !== undefined) return { value: opts.flag, source: "flag" };
  if (opts.project !== undefined && hasFallbackShape(opts.project, opts.fallback)) return { value: opts.project, source: "project" };
  if (opts.install !== undefined && hasFallbackShape(opts.install, opts.fallback)) return { value: opts.install, source: "install" };
  return { value: opts.fallback, source: "default" };
}

/** Resolve a setting with flag, project, install, and fallback precedence. */
export function resolveSetting<T>(opts: { flag?: T; project?: T; install?: T; fallback: T }): T {
  return resolveWithSource(opts).value;
}

/**
 * Settings model-allowlist patterns, empty when the user set none.
 *
 * Empty means EVERY model that harness offers is allowed. Orch ships no built-in
 * allowlist: a hardcoded default silently pinned every spawn to the one family that
 * happened to be listed, and an orchestrator could not tell a rejected model from an
 * applied one. Restricting models is an explicit `models.allowed` opt-in, per harness.
 */
export function allowedModelPatterns(settings: OrchSettings, harness: AdapterId): string[] {
  return allowlistWithDefault(settings.models.allowed[harness] ?? [], settings.defaults.models[harness]);
}

/** An allowlist with the harness's default model on it. An empty list stays empty: it already allows every model. */
export function allowlistWithDefault(patterns: readonly string[], recorded: string | undefined): string[] {
  if (recorded === undefined || patterns.length === 0) return [...patterns];
  const { bare } = splitThinkingSuffix(recorded);
  return matchesModelPattern(patterns, bare) ? [...patterns] : [...patterns, bare];
}

function globToRegex(pattern: string): RegExp {
  const escaped = pattern.replace(/[.+^${}()|[\]\\]/g, (char) => `\\${char}`);
  return new RegExp(`^${escaped.replace(/\*/g, ".*")}$`);
}

/** True when one of the allowlist patterns (`*` globs) matches the bare model. */
export function matchesModelPattern(patterns: readonly string[], bareModel: string): boolean {
  return patterns.some((pattern) => globToRegex(pattern).test(bareModel));
}
/**
 * The log level every logger must use: ORCH_LOG_LEVEL, else `logging.level` from
 * settings.json, else the default. One resolver, because four call sites had
 * hardcoded `"info"` and the setting was accepted, displayed by `orch settings`
 * and then ignored. An unrecognised env value is not a level, so it does not get
 * to outrank the file the user actually wrote.
 */
/** ORCH_LOG_LEVEL outranks the file; an unrecognised env value does not. */
export function logLevelFor(settings: InstallSettings | null): LogLevel {
  const env = process.env.ORCH_LOG_LEVEL;
  if (env !== undefined && isLogLevel(env)) return env;
  return settings?.logging.level ?? SETTINGS_DEFAULTS.logging.level;
}


import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import * as fs from "node:fs";
import * as path from "node:path";
import { isDeepStrictEqual } from "node:util";
import { settingsTemporaryPath } from "../settings/schema.ts";
import { declaredRuntime } from "../settings/read.ts";
import { contextArgv, workerPolicyFrom } from "../policy/workers.ts";
import { presenceEntry } from "../presence/store.ts";
import { errnoCode, errorMessage, isRecord, isUnknownArray, packageManifest, packageRoot, reinstallCommand } from "../util.ts";
import { textValue } from "../text.ts";
import { CLAUDE_PLUGIN_ID, claudeMarketplaceFile, claudeMarketplaceText, claudeUserSettingsPath, withLeadPlugin, CLAUDE_MOD_FILE, claudeModBundlePath, claudePluginDir, claudePluginFiles, claudeSettingsPath, claudeWorkerSettingsPath } from "./claude-plugin.ts";
import { CLAUDE_HOOK_EVENTS, CLAUDE_HOOK_MATCHERS, claudeHookCommand, claudeHookShimPath, claudeHooksSettingsPath } from "./claude-hooks.ts";
import { agentStateFrom } from "../agent-state.ts";
import { buildHeadlessArgv, buildInteractiveArgv, exitedState, launchCompaction, shimRole, type AgentState } from "../shared/harness.ts";
import { lastAssistantFromJsonl } from "../shared/transcript.ts";
import { HARNESS_SESSION_ENV } from "../shared/session-env.ts";
import { resumeBy } from "./resume-argv.ts";
import { posix } from "../shared/prerequisites.ts";
import type { AdapterCommand, AgentAdapter, ExtensionRole, Extensions, LifecycleVerb, ModelCatalogue, Prerequisite, ResultExtractionInput, SessionViewInput, ShimInstallOpts, SpawnOpts, StateDetectionInput, MessageRequest, ThinkingStrategy } from "../types/adapter.ts";
import type { SessionView } from "../protocol/shapes/session.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { CheckResult } from "../types/doctor.ts";
import type { Logger, OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { ContextSwitches, ThinkingLevel, WorkerPolicy } from "../types/policy.ts";
import { CLAUDE_EFFORT_LEVELS, CLAUDE_HOOKS_SUPPORTED, CLAUDE_MOD_SUPPORTED, CLAUDE_TOOLS } from "../../extensions/claude/vocabulary.ts";
import { installedBinaryVersion } from "./claude-version.ts";
import { readOnlyTools } from "../policy/read-only.ts";
import type { Here } from "../protocol/shapes/host.ts";
import type { Machine } from "../machine.ts";

/** The executable of Claude Code. */
const CLAUDE_BIN = "claude";

/** State input for Claude, identified by its hook-owned presence key. */
interface ClaudeStateDetectionInput extends StateDetectionInput {
  readonly key: string;
}

/** Result input for Claude, identified by its hook-owned presence key. */
interface ClaudeResultExtractionInput extends ResultExtractionInput {
  readonly key: string;
}

function readTextFile(file: string | undefined): string | undefined {
  if (!file) return undefined;
  try {
    return fs.readFileSync(file, "utf8");
  } catch {
    return undefined;
  }
}

/** Claude Code lists its models in the answer to the stream-json `initialize` control request.
 *  No setting sources and no persistence, so the query fires no hook and writes no session. */
const CLAUDE_MODELS_ARGV = ["-p", "--setting-sources", "", "--no-session-persistence", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose"] as const;
const CLAUDE_MODELS_REQUEST = `${JSON.stringify({ type: "control_request", request_id: "models", request: { subtype: "initialize" } })}\n`;

/** One `ModelInfo` row of the initialize answer. */
function claudeModelRow(entry: unknown): HarnessModel[] {
  if (!isRecord(entry) || typeof entry.value !== "string" || !entry.value) return [];
  return [{
    spec: entry.value,
    ...(typeof entry.displayName === "string" && entry.displayName ? { label: entry.displayName } : {}),
    ...(typeof entry.resolvedModel === "string" && entry.resolvedModel && entry.resolvedModel !== entry.value ? { resolved: entry.resolvedModel } : {}),
  }];
}

/** The `models` of the initialize control response, the one line of stdout that carries it. */
function parseClaudeModelsOutput(stdout: string): readonly HarnessModel[] {
  for (const line of stdout.split(/\r?\n/)) {
    if (!line.includes("control_response")) continue;
    let message: unknown;
    try {
      message = JSON.parse(line);
    } catch {
      continue;
    }
    if (!isRecord(message) || !isRecord(message.response) || !isRecord(message.response.response)) continue;
    const models = message.response.response.models;
    if (Array.isArray(models)) return models.flatMap(claudeModelRow);
  }
  return [];
}

/** Claude's token count at which a session compacts its conversation. */
const COMPACT_WINDOW_ENV = "CLAUDE_CODE_AUTO_COMPACT_WINDOW";

/** Claude's switch for the claude.ai connectors, which `--strict-mcp-config` does not name. */
const CLAUDEAI_MCP_ENV = "ENABLE_CLAUDEAI_MCP_SERVERS";

/** A settings file with one policy's connector switch in place of whatever it held. The file's `env`
 *  overrides the process env, so it never holds the compaction point: each launch sets that for its
 *  own model. */
function withConnectorSwitch(current: Record<string, unknown>, policy: WorkerPolicy): Record<string, unknown> {
  const { env: _fileEnv, ...rest } = current;
  const { [COMPACT_WINDOW_ENV]: _launchOwned, [CLAUDEAI_MCP_ENV]: _connectorsOwned, ...userEnv } = isRecord(current.env) ? current.env : {};
  const env = policy.inheritMcp ? userEnv : { ...userEnv, [CLAUDEAI_MCP_ENV]: "false" };
  return { ...rest, ...(Object.keys(env).length ? { env } : {}) };
}

/** The install's worker settings, without hooks and with its connector policy. */
function withOrchKeys(current: Record<string, unknown>, settings: OrchSettings): Record<string, unknown> {
  const { hooks: _owned, ...rest } = current;
  return withConnectorSwitch(withWorkerPlugin(rest), workerPolicyFrom(settings));
}

/** orch's hook entries, one per Claude hook event. */
function claudeHooks(root: string, orchDir: OrchDir, settings: OrchSettings, getenv: Machine["getenv"]): Record<string, unknown> {
  const shim = claudeHookShimPath(root);
  const runtime = declaredRuntime(settings);
  return Object.fromEntries(CLAUDE_HOOK_EVENTS.map((event) => {
    const matcher = CLAUDE_HOOK_MATCHERS[event];
    const hooks = [{ type: "command", command: claudeHookCommand(shim, event, runtime, orchDir, getenv) }];
    return [event, [matcher === undefined ? { hooks } : { matcher, hooks }]];
  }));
}

/** The mod takes each delivery as a prompt. An agent asks by ending its turn on a question. */
const MOD_EXTENSION: ExtensionRole = { id: "mod", bridge: { takes: ["dispatch", "message", "answer", "abort", "model"], asks: "turn" }, hooks: null, supported: CLAUDE_MOD_SUPPORTED };

/** SessionStart reports the session before any prompt; UserPromptSubmit reports each prompt Claude takes. */
const HOOKS_EXTENSION: ExtensionRole = { id: "hooks", bridge: null, hooks: { reports: ["start", "prompt"] }, supported: CLAUDE_HOOKS_SUPPORTED };

function runsHooks(opts: SpawnOpts): boolean {
  return opts.extension === HOOKS_EXTENSION.id;
}

/** Workers load the mod through --plugin-dir, never twice through the marketplace. */
function withWorkerPlugin(current: Record<string, unknown>): Record<string, unknown> {
  const plugins = isRecord(current.enabledPlugins) ? current.enabledPlugins : {};
  return { ...current, enabledPlugins: { ...plugins, [CLAUDE_PLUGIN_ID]: false } };
}

/** What reading a settings file of orch's found. Only ENOENT is `absent`. */
type WorkerSettingsRead =
  | { readonly kind: "absent" }
  | { readonly kind: "unreadable"; readonly reason: string }
  | { readonly kind: "malformed"; readonly reason: string }
  | { readonly kind: "ok"; readonly value: Record<string, unknown> };

function readWorkerSettings(settingsPath: string): WorkerSettingsRead {
  let raw: string;
  try {
    raw = fs.readFileSync(settingsPath, "utf8");
  } catch (error: unknown) {
    return errnoCode(error) === "ENOENT" ? { kind: "absent" } : { kind: "unreadable", reason: `cannot read ${settingsPath}: ${errorMessage(error)}` };
  }
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return { kind: "malformed", reason: `malformed ${settingsPath}` };
  }
  return isRecord(parsed) ? { kind: "ok", value: parsed } : { kind: "malformed", reason: `malformed ${settingsPath}` };
}

/** The install file as setup, sync and doctor read it: absent is empty, so setup creates it; a file
 *  orch cannot read or parse is the reason, since it holds the user's keys and a rewrite would lose them. */
function installSettingsOrEmpty(settingsPath: string): Record<string, unknown> | string {
  const read = readWorkerSettings(settingsPath);
  switch (read.kind) {
    case "ok": return read.value;
    case "absent": return {};
    case "unreadable":
    case "malformed": return read.reason;
    default: {
      const exhaustive: never = read;
      throw new Error(`unknown read ${String(exhaustive)}`);
    }
  }
}

/** The install file as a launch reads it: present and parsed. */
function installSettingsForLaunch(settingsPath: string): Record<string, unknown> {
  const read = readWorkerSettings(settingsPath);
  if (read.kind === "absent") throw new Error(`no ${settingsPath}; run orch setup`);
  if (read.kind !== "ok") throw new Error(`${read.reason}; fix the JSON by hand, then run orch setup`);
  return read.value;
}

/** The hooks install file as a launch reads it: holding every orch hook, since a hooks worker with none never reports. */
function hooksSettingsForLaunch(settingsPath: string): Record<string, unknown> {
  const value = installSettingsForLaunch(settingsPath);
  const hooks = value.hooks;
  if (!isRecord(hooks) || !CLAUDE_HOOK_EVENTS.every((event) => event in hooks)) throw new Error(`${settingsPath} lacks orch's hooks; run orch setup`);
  return value;
}

/** The install file a launch reads, checked for what its extension needs. */
function launchInstall(opts: SpawnOpts & { readonly orchDir: OrchDir }): { readonly file: string; readonly value: () => Record<string, unknown> } {
  if (!runsHooks(opts)) {
    const file = claudeSettingsPath(opts.orchDir);
    return { file, value: () => installSettingsForLaunch(file) };
  }
  const file = claudeHooksSettingsPath(opts.orchDir);
  return { file, value: () => hooksSettingsForLaunch(file) };
}

/** The text a running Claude session takes for each lifecycle verb; it has none for reload or restart. */
const CLAUDE_LIFECYCLE_TEXT: Readonly<Record<LifecycleVerb, { text: string } | undefined>> = { reset: { text: "/clear" }, reload: undefined, restart: undefined };

/** Load orch's settings into a session orch spawns, and into no other session. A launch with a policy
 *  gets that policy's worker file, which this writes: an argv built with an `orchDir` is a launch on
 *  this host. One built with none writes nothing. */
function settingsArgv(opts: SpawnOpts): string[] {
  const orchDir = opts.orchDir;
  if (!orchDir) return [];
  const install = launchInstall({ ...opts, orchDir });
  if (opts.workers === undefined) {
    if (runsHooks(opts)) install.value();
    return ["--settings", install.file];
  }
  return ["--settings", workerSettingsFile(install, opts.workers)];
}

/** Load the installed plugin only in the mod sessions orch launches. */
function pluginArgv(opts: SpawnOpts): string[] {
  if (!opts.orchDir || runsHooks(opts)) return [];
  const directory = claudePluginDir(opts.orchDir);
  const mod = path.join(directory, CLAUDE_MOD_FILE);
  if (!fs.existsSync(mod)) throw new Error(`no ${mod}; run orch setup`);
  return ["--plugin-dir", directory];
}

/** Claude's flags that keep MCP servers, skills and its Monitor tool out of a worker. A bare `--disallowedTools`
 *  name takes the tool, and what it carries, out of context; `/clear` still works. The `=` form keeps
 *  the variadic flag from taking the prompt after it. */
const CLAUDE_CONTEXT_SWITCHES: ContextSwitches = { mcp: ["--strict-mcp-config"], skills: ["--disallowedTools=Skill"], lead: ["--disallowedTools=Monitor"] };

/** Claude's `--tools` for a read-only worker: the tools that read, and the two that write when it has an output directory. */
function readOnlyArgv(opts: SpawnOpts): string[] {
  const readOnly = opts.workers === undefined ? null : opts.workers.readOnly;
  return readOnly === null ? [] : ["--tools", readOnlyTools(CLAUDE_TOOLS, readOnly).join(",")];
}

/** The worker settings file as orch writes it: the user's keys beside orch's values. A file orch cannot parse throws. */
function expectedWorkerSettings(settingsPath: string, settings: OrchSettings): { current: Record<string, unknown>; expected: Record<string, unknown> } {
  const current = installSettingsOrEmpty(settingsPath);
  if (typeof current === "string") throw new Error(`${current}; fix the JSON by hand, then run orch setup`);
  return { current, expected: withOrchKeys(current, settings) };
}

/** The hooks install file: the mod install file's keys with orch's hook entries. */
function expectedHooksSettings(installed: Record<string, unknown>, root: string, orchDir: OrchDir, settings: OrchSettings, getenv: Machine["getenv"]): Record<string, unknown> {
  return { ...installed, hooks: claudeHooks(root, orchDir, settings, getenv) };
}

/** Write a file orch derives whole when its text differs. True when it wrote. */
function syncDerivedFile(file: string, contents: Record<string, unknown>): boolean {
  if (readTextFile(file) === settingsText(contents)) return false;
  writeWorkerSettings(file, contents);
  return true;
}

function settingsText(contents: Record<string, unknown>): string {
  return `${JSON.stringify(contents, null, 2)}\n`;
}

/** Write `text` beside `file` under a temp name and hand it to `publish`; the temp file goes either way. */
function throughTemporary(file: string, text: string, publish: (temporary: string) => void): void {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  const temporary = settingsTemporaryPath(file);
  try {
    fs.writeFileSync(temporary, text);
    publish(temporary);
  } finally {
    fs.rmSync(temporary, { force: true });
  }
}

/** Replace the install file whole, so a reader never sees half of it. Every failure throws. */
function writeWorkerSettings(settingsPath: string, contents: Record<string, unknown>): void {
  throughTemporary(settingsPath, settingsText(contents), (temporary) => { fs.renameSync(temporary, settingsPath); });
}

/** Publish a worker file that never changes once it exists. A hard link never replaces a file, so
 *  nothing is written over a file a running Claude holds; `EEXIST` is the same snapshot already there,
 *  since the name is the digest of these bytes. */
function publishSnapshot(file: string, text: string): void {
  throughTemporary(file, text, (temporary) => {
    try {
      fs.linkSync(temporary, file);
    } catch (error: unknown) {
      if (errnoCode(error) !== "EEXIST") throw error;
    }
  });
}

/** The settings file a launch under `policy` passes Claude: the install file with this policy's
 *  connector switch, named for the digest of its text. Written on every call; the install file is read, never it. */
function workerSettingsFile(install: ReturnType<typeof launchInstall>, policy: WorkerPolicy): string {
  const text = settingsText(withConnectorSwitch(withWorkerPlugin(install.value()), policy));
  const file = claudeWorkerSettingsPath(install.file, createHash("sha256").update(text).digest("hex"));
  publishSnapshot(file, text);
  return file;
}

/** Rewrite the worker settings file when a settings change left it behind: the path written, or null. */
function syncWorkerSettings(orchDir: OrchDir, settings: OrchSettings, getenv: Machine["getenv"]): string | null {
  const settingsPath = claudeSettingsPath(orchDir);
  const { current, expected } = expectedWorkerSettings(settingsPath, settings);
  let wrote = false;
  if (!isDeepStrictEqual(current, expected)) {
    writeWorkerSettings(settingsPath, expected);
    wrote = true;
  }
  wrote = syncDerivedFile(claudeHooksSettingsPath(orchDir), expectedHooksSettings(expected, packageRoot(), orchDir, settings, getenv)) || wrote;
  const files = expectedPluginFiles(packageRoot(), orchDir, settings);
  if (files !== undefined) wrote = syncPluginFiles(orchDir, files) || wrote;
  return wrote ? settingsPath : null;
}

function expectedPluginFiles(root: string, orchDir: OrchDir, settings: OrchSettings): Readonly<Record<string, string>> | undefined {
  const mod = readTextFile(claudeModBundlePath(root));
  return mod === undefined ? undefined : claudePluginFiles(orchDir, settings, packageManifest().version, mod);
}

/** Replace each differing plugin file whole. */
function syncPluginFiles(orchDir: OrchDir, files: Readonly<Record<string, string>>): boolean {
  let wrote = false;
  for (const [relative, text] of Object.entries(files)) {
    const file = path.join(claudePluginDir(orchDir), relative);
    if (readTextFile(file) === text) continue;
    throughTemporary(file, text, (temporary) => { fs.renameSync(temporary, file); });
    wrote = true;
  }
  return wrote;
}

function installLeadSettings(orchDir: OrchDir, getenv: Machine["getenv"]): void {
  const file = claudeUserSettingsPath(getenv);
  const current = installSettingsOrEmpty(file);
  if (typeof current === "string") {
    process.stdout.write(`  warning: ${current}; left ${file} unchanged\n`);
    return;
  }
  const expected = withLeadPlugin(current, orchDir);
  if (!isDeepStrictEqual(current, expected)) writeWorkerSettings(file, expected);
}

/** Install both extensions: the worker settings, the hooks settings with the hook shim, and the built plugin. */
function installClaudeExtensions(orchDir: OrchDir, settings: OrchSettings, logger: Logger, pkgRoot: string, getenv: Machine["getenv"]): void {
  const settingsPath = claudeSettingsPath(orchDir);
  const expected = expectedWorkerSettings(settingsPath, settings).expected;
  writeWorkerSettings(settingsPath, expected);
  writeWorkerSettings(claudeHooksSettingsPath(orchDir), expectedHooksSettings(expected, pkgRoot, orchDir, settings, getenv));
  process.stdout.write(`Claude Code hooks: wrote ${claudeHooksSettingsPath(orchDir)}\n`);
  const shim = claudeHookShimPath(pkgRoot);
  if (!fs.existsSync(shim)) {
    logger.warn("claude.shim-missing", { path: shim });
    process.stdout.write(`  warning: ${shim} is missing from the install; fix: ${reinstallCommand()}\n`);
  }
  const files = expectedPluginFiles(pkgRoot, orchDir, settings);
  if (files === undefined) {
    const bundle = claudeModBundlePath(pkgRoot);
    logger.warn("claude.mod-missing", { path: bundle });
    process.stdout.write(`  warning: ${bundle} is missing from the install; fix: ${reinstallCommand()}\n`);
    return;
  }
  syncPluginFiles(orchDir, files);
  const marketplace = claudeMarketplaceFile(orchDir);
  const text = claudeMarketplaceText();
  if (readTextFile(marketplace) !== text) throughTemporary(marketplace, text, (temporary) => { fs.renameSync(temporary, marketplace); });
  installLeadSettings(orchDir, getenv);
  process.stdout.write(`Claude Code plugin: wrote ${claudePluginDir(orchDir)}\n`);
}

/** Check orch's private Claude settings file against what setup would write. */
export function diagnoseClaudeShim(root: string, orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): CheckResult {
  const settingsPath = claudeSettingsPath(orchDir);
  const id = "claude-plugin";
  const label = "Claude plugin";
  const rewrite = (detail: string): CheckResult => ({
    id, label, status: "warn", detail,
    fix: { description: "rewrite orch's Claude settings and plugin", apply: () => { installClaudeExtensions(orchDir, settings, logger, root, getenv); } },
  });
  const fileSettings = installSettingsOrEmpty(settingsPath);
  // A file orch cannot parse holds the user's keys too; rewriting it would lose them.
  if (typeof fileSettings === "string") return { id, label, status: "fail", detail: `${fileSettings}; fix the JSON by hand` };

  const userPath = claudeUserSettingsPath(getenv);
  const userSettings = installSettingsOrEmpty(userPath);
  if (typeof userSettings === "string") return { id, label, status: "fail", detail: `${userSettings}; fix the JSON by hand` };
  const files = expectedPluginFiles(root, orchDir, settings);
  if (files === undefined) return { id, label, status: "warn", detail: `${claudeModBundlePath(root)} is missing; fix: run orch setup` };
  if (!isDeepStrictEqual(fileSettings, withOrchKeys(fileSettings, settings))) return rewrite(`missing or stale ${settingsPath}`);
  const stale = Object.entries(files).find(([relative, text]) => readTextFile(path.join(claudePluginDir(orchDir), relative)) !== text);
  if (stale !== undefined) return rewrite(`missing or stale ${path.join(claudePluginDir(orchDir), stale[0])}`);
  const marketplace = claudeMarketplaceFile(orchDir);
  if (readTextFile(marketplace) !== claudeMarketplaceText()) return rewrite(`missing or stale ${marketplace}`);
  if (!isDeepStrictEqual(userSettings, withLeadPlugin(userSettings, orchDir))) return rewrite(`missing or stale ${userPath}`);
  return { id, label, status: "ok", detail: `orch's Claude plugin is current (${claudePluginDir(orchDir)})` };
}

/** Check orch's hooks settings file and the hook shim it runs against what setup would write. */
export function diagnoseClaudeHooks(root: string, orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): CheckResult {
  const hooksPath = claudeHooksSettingsPath(orchDir);
  const id = "claude-hooks";
  const label = "Claude hooks shim";
  const fileSettings = installSettingsOrEmpty(claudeSettingsPath(orchDir));
  if (typeof fileSettings === "string") return { id, label, status: "fail", detail: `${fileSettings}; fix the JSON by hand` };
  const shim = claudeHookShimPath(root);
  if (!fs.existsSync(shim)) return { id, label, status: "warn", detail: `${shim} is missing; fix: run orch setup` };
  const expected = expectedHooksSettings(withOrchKeys(fileSettings, settings), root, orchDir, settings, getenv);
  if (readTextFile(hooksPath) === settingsText(expected)) return { id, label, status: "ok", detail: `all orch Claude hooks are current (${shim})` };
  return {
    id, label, status: "warn", detail: `missing or stale orch Claude hooks in ${hooksPath}`,
    fix: { description: "rewrite orch's Claude settings, hooks and plugin", apply: () => { installClaudeExtensions(orchDir, settings, logger, root, getenv); } },
  };
}

/** What the installed Claude says of a plugin directory: why it does not load the plugin, or undefined when it does. */
export type PluginRefusal = (pluginDir: string) => Promise<string | undefined>;

function fileErrors(file: unknown): unknown[] {
  return isRecord(file) && isUnknownArray(file.errors) ? file.errors : [];
}

/** The first error of a `claude plugin validate --json` report. */
function reportedRefusal(report: unknown): string | undefined {
  if (!isRecord(report) || report.success !== false) return undefined;
  const contents: unknown[] = isUnknownArray(report.contents) ? report.contents : [];
  const messages = [report.manifest, ...contents].flatMap(fileErrors).flatMap((error) => (isRecord(error) && typeof error.message === "string" ? [error.message] : []));
  return messages[0] ?? "claude plugin validate failed";
}

/** Ask the installed Claude to validate the plugin, the way it does before a session loads it.
 *  No Claude on PATH gives undefined: the install check reports that. */
function claudeRefusal(timeoutMs: number): PluginRefusal {
  return (pluginDir) => new Promise((resolve) => {
    execFile(CLAUDE_BIN, ["plugin", "validate", pluginDir, "--json"], { timeout: timeoutMs }, (error, stdout) => {
      if (error !== null && errnoCode(error) === "ENOENT") { resolve(undefined); return; }
      try {
        const report: unknown = JSON.parse(stdout);
        resolve(reportedRefusal(report));
      } catch {
        resolve(error === null ? undefined : `claude plugin validate gave no report: ${errorMessage(error)}`);
      }
    });
  });
}

/** The plugin files are current, and the installed Claude loads the mod they hold. */
export async function diagnoseClaudePlugin(root: string, orchDir: OrchDir, settings: OrchSettings, logger: Logger, refusal: PluginRefusal, getenv: Machine["getenv"]): Promise<CheckResult> {
  const files = diagnoseClaudeShim(root, orchDir, settings, logger, getenv);
  if (files.status !== "ok") return files;
  const refused = await refusal(claudePluginDir(orchDir));
  if (refused === undefined) return files;
  // No rewrite fixes this: the mod and the installed Claude disagree on the mods API.
  return { id: files.id, label: files.label, status: "fail", detail: `the installed Claude does not load the mod of orch: ${refused}` };
}

/**
 * Claude Code adapter. The mod or the hook shim reports presence: `idle` at session start and
 * after `/clear`, `working` on each prompt, `asking` on a turn ending on a question, and `done`,
 * `aborted` or `error` at the turn's end. Both ask orchd to rule on Bash, Edit and Write calls
 * through the `tool-gate` RPC.
 */
class ClaudeAdapter implements AgentAdapter {
  readonly id = "claude" as const;
  readonly install: Prerequisite = {
    install: { ...posix("curl -fsSL https://claude.ai/install.sh | bash"), windows: "irm https://claude.ai/install.ps1 | iex" },
    signIn: "claude auth",
  };
  readonly preferredForm = null;
  readonly skillsDir = "~/.claude/skills";

  readonly thinking: ThinkingStrategy = {
    launchArgs: (level: ThinkingLevel): readonly string[] => ["--effort", CLAUDE_EFFORT_LEVELS[level]],
    set: (_level: ThinkingLevel): void => {
      // Claude effort is launch-only; running sessions cannot change it.
    },
  };
  readonly workerLaunch = null;
  readonly modelControl = null;
  /** `/clear` starts a fresh conversation; the mod then reports it idle. */
  readonly lifecycleControl = { lifecycleCmd: (verb: LifecycleVerb): { text: string } | undefined => CLAUDE_LIFECYCLE_TEXT[verb] };
  readonly sessionView = { readSessionView: (input: SessionViewInput): SessionView | undefined => this.readSessionView(input) };
  readonly workspaceTrust = null;
  readonly shim = shimRole(this);
  /** Sync the worker connector switch and the plugin derived from orch's settings. */
  readonly settingsFile = { sync: (orchDir: OrchDir, settings: OrchSettings, getenv: Machine["getenv"]): string | null => syncWorkerSettings(orchDir, settings, getenv) };
  readonly defaultModel = null;
  readonly models = { listModels: (catalogue: ModelCatalogue): readonly HarnessModel[] => parseClaudeModelsOutput(catalogue.read(CLAUDE_BIN, CLAUDE_MODELS_ARGV, CLAUDE_MODELS_REQUEST)) };
  readonly modelWarm = { warmModels: (catalogue: ModelCatalogue): Promise<void> => catalogue.warm(CLAUDE_BIN, CLAUDE_MODELS_ARGV, CLAUDE_MODELS_REQUEST) };
  /** Claude takes one point per launch, and a running session cannot change its model. */
  readonly compaction = launchCompaction((tokens) => ({ env: { [COMPACT_WINDOW_ENV]: String(tokens) }, args: [] }), [COMPACT_WINDOW_ENV]);
  /** The mod by default; the classic hooks when the user picks them. */
  readonly extensions: Extensions = [MOD_EXTENSION, HOOKS_EXTENSION];
  readonly version = { installed: (timeoutMs: number, getenv: Machine["getenv"]): string | null => installedBinaryVersion(CLAUDE_BIN, timeoutMs, getenv) };
  readonly acp = null;
  readonly server = null;
  readonly resume = resumeBy(this, "--resume");
  readonly commandGate = true;
  readonly readOnly = { tools: CLAUDE_TOOLS };

  /** Claude Code exports CLAUDECODE=1 into every subprocess it runs. */
  readonly sessionEnvMarker = HARNESS_SESSION_ENV.claude.marker;

  /** Claude Code exports its per-session UUID, telling parallel sessions apart. */
  readonly sessionIdEnv = HARNESS_SESSION_ENV.claude.sessionId;

  /** Claude Code exports its own pid, which outlives each `orch` invocation. */
  readonly sessionPidEnv = HARNESS_SESSION_ENV.claude.sessionPid;

  interactiveArgv(opts: SpawnOpts): readonly string[] {
    const argv = [...buildInteractiveArgv(CLAUDE_BIN, opts), ...settingsArgv(opts), ...pluginArgv(opts), ...contextArgv(CLAUDE_CONTEXT_SWITCHES, opts), ...readOnlyArgv(opts)];
    if (opts.thinking !== undefined) argv.push(...this.thinking.launchArgs(opts.thinking));
    return argv;
  }

  /** Run Claude Code's print mode for detached workers. */
  headlessCmd(prompt: string, opts: SpawnOpts): string[] {
    const flags = ["-p", ...settingsArgv(opts), ...pluginArgv(opts), ...contextArgv(CLAUDE_CONTEXT_SWITCHES, opts), ...readOnlyArgv(opts)];
    if (opts.thinking !== undefined) flags.push(...this.thinking.launchArgs(opts.thinking));
    return buildHeadlessArgv(CLAUDE_BIN, flags, opts, prompt);
  }

  /** Read the status reported by Claude's mod or hook shim. */
  detectState(input: ClaudeStateDetectionInput, here: Here, orchDir: OrchDir): AgentState {
    const presence = presenceEntry(here, orchDir, input.key);
    if (presence) {
      const state = presence.status?.state;
      if (state !== undefined) return agentStateFrom(state);
    }
    return exitedState(input) ?? "unknown";
  }

  /** Messaging uses the mod's bridge, or keys for the hooks. */
  message(_request: MessageRequest): AdapterCommand | undefined {
    return undefined;
  }

  /** Prefer the daemon-reported result, then Claude transcript JSONL, then native output. */
  extractResult(input: ClaudeResultExtractionInput, here: Here, orchDir: OrchDir): string | undefined {
    const presence = presenceEntry(here, orchDir, input.key);
    const resultText = textValue(presence?.result);
    if (resultText !== undefined) return resultText;

    const statusTranscript = presence?.status?.sessionPath ?? undefined;
    const transcriptText = lastAssistantFromJsonl(readTextFile(input.sessionPath ?? statusTranscript));
    if (transcriptText !== undefined) return transcriptText;

    const outputText = lastAssistantFromJsonl(input.output);
    if (outputText !== undefined) return outputText;
    // Claude's print mode normally emits plain final text rather than JSONL.
    const plainOutput = textValue(input.output);
    if (plainOutput !== undefined) return plainOutput;

    return textValue(presence?.status?.lastText);
  }

  /** Read the transcript tail for the last assistant text; state stays presence-driven. */
  readSessionView(input: SessionViewInput): SessionView | undefined {
    const text = lastAssistantFromJsonl(readTextFile(input.sessionPath) ?? input.output);
    return text === undefined ? undefined : { lastText: text };
  }

  /** Write orch's private Claude settings file. orch ships no Claude subagent
   *  definitions — every dispatch goes through orch itself. Skills are not installed
   *  here either: they are read by every harness, so setup writes them once into the
   *  configured roots rather than once per adapter. */
  installShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"], _opts?: ShimInstallOpts): void {
    installClaudeExtensions(orchDir, settings, logger, packageRoot(), getenv);
  }

  /** Verify both extensions installShim writes: the hooks first, then the plugin. */
  async diagnoseShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): Promise<CheckResult> {
    const hooks = diagnoseClaudeHooks(packageRoot(), orchDir, settings, logger, getenv);
    if (hooks.status !== "ok") return hooks;
    const plugin = await diagnoseClaudePlugin(packageRoot(), orchDir, settings, logger, claudeRefusal(settings.timeouts.adapter_command_ms), getenv);
    return plugin.status === "ok" ? { ...plugin, detail: `${plugin.detail}; ${hooks.detail}` } : plugin;
  }
}

/** Shared Claude adapter instance for command wiring. */
export const claudeAdapter = new ClaudeAdapter();

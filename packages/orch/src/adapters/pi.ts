import * as fs from "node:fs";
import * as path from "node:path";
import { presenceEntry } from "../presence/store.ts";
import { ARROW, errnoCode, isRecord, linkOrCopy, readJsonFile, toolDir } from "../util.ts";
import { blockText, isToolCallContentBlock, parseSession } from "../session.ts";
import { extensionBundlePath } from "../bridge-bundles/metadata.ts";
import { computeCodeHash } from "../daemon/client/process.ts";
import { packageRoot, reinstallCommand } from "../util.ts";
import { agentStateFrom } from "../agent-state.ts";
import { NO_COMPACTION, type AgentState } from "../shared/harness.ts";
import { HARNESS_SESSION_ENV } from "../shared/session-env.ts";
import { resumeBy } from "./resume-argv.ts";
import { everywhere } from "../shared/prerequisites.ts";
import type { AdapterCommand, AgentAdapter, CompactionLaunch, Extensions, LifecycleVerb, ModelCatalogue, ModelRequest, Prerequisite, ReadOnlyRole, ResultExtractionInput, SessionViewInput, ShimInstallOpts, SpawnOpts, StateDetectionInput, MessageRequest, ThinkingStrategy } from "../types/adapter.ts";
import type { SessionView, SessionViewEntry } from "../protocol/shapes/session.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { ContextSwitches, ThinkingLevel, WorkerPolicy } from "../types/policy.ts";
import { contextArgv } from "../policy/workers.ts";
import { PI_TOOLS } from "../../extensions/pi/vocabulary.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { CheckResult, FixDescriptor } from "../types/doctor.ts";
import type { ExtensionName, Logger, OrchDir, SessionEntry, ToolCallContentBlock } from "../types/core.ts";
import type { Here } from "../protocol/shapes/host.ts";
import type { Machine } from "../machine.ts";

/** Fewest columns a pi model row has. */
const PI_MODEL_ROW_COLUMNS = 6;

/** State input for pi, identified by its orch presence key. */
export interface PiStateDetectionInput extends StateDetectionInput {
  /** Presence key whose status.json is authoritative. */
  readonly key: string;
}

/** Result input for pi, identified by its orch presence key. */
export interface PiResultExtractionInput extends ResultExtractionInput {
  /** Presence key whose results.jsonl is authoritative. */
  readonly key: string;
}

/** pi's own config root, and the files under it orch reads or writes. */
function piAgentDir(getenv: Machine["getenv"]): string {
  return toolDir(getenv, "PI_CODING_AGENT_DIR", ".pi", "agent");
}

function piExtensionDir(getenv: Machine["getenv"]): string {
  return path.join(piAgentDir(getenv), "extensions");
}
/** pi's shipped bundle, built from extensions/pi/. */
const PI_EXTENSION: ExtensionName = "pi-bridge";

/** The tokens that pick the launch model and give the harness its model allowlist to cycle in its own picker. */
function modelSelectionArgv(
  flags: { model: string; cycle: string },
  opts: SpawnOpts,
): string[] {
  const argv = opts.model ? [flags.model, opts.model] : [];
  const patterns = opts.allowedModels?.length ? opts.allowedModels.join(",") : "";
  if (patterns) argv.push(flags.cycle, patterns);
  return argv;
}

/** Tool-gating flags for one worker: unrestricted unless the policy names an allowlist.
 *  `dropBuiltinTools` is the harness's own spelling of "built-ins off, extension tools on". */
export function toolPolicyArgv(
  dropBuiltinTools: string,
  policy: WorkerPolicy | undefined,
  tools: string | undefined,
): string[] {
  const allow = tools ?? (policy?.allowTools.length ? policy.allowTools.join(",") : undefined);
  const argv = policy?.builtinTools === false ? [dropBuiltinTools] : [];
  if (allow) argv.push("--tools", allow);
  return argv;
}

/**
 * Parse pi's supported `--list-models` table into orch's provider/id vocabulary.
 * pi exposes its built-in and authenticated custom registry through this CLI
 * command rather than a stable models file; the adapter owns this parsing.
 */
export function parsePiModelsOutput(output: string): readonly HarnessModel[] {
  const lines = output
    .replace(/\u001b\[[0-?]*[ -/]*[@-~]/g, "")
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);
  const header = lines.findIndex((line) => /^provider\s+model\s+context\b/.test(line));
  if (header < 0) return [];

  const specs = new Set<string>();
  for (const line of lines.slice(header + 1)) {
    const columns = line.split(/\s+/);
    const [provider, model] = columns;
    if (columns.length < PI_MODEL_ROW_COLUMNS || !provider || !model || !/^[A-Za-z0-9][A-Za-z0-9._-]*$/.test(provider)) continue;
    specs.add(`${provider}/${model}`);
  }
  return [...specs].map((spec) => ({ spec }));
}

/** Ask pi itself which authenticated models it can run. */
const PI_MODELS_ARGV = ["--list-models"] as const;

/** Pre-approve a workspace in a harness's trust store so its first launch does not block. */
function writeTrustEntry(trustFile: string, cwd: string) {
  const resolved = path.resolve(cwd);
  const parsed = readJsonFile(trustFile);
  const map = isRecord(parsed) ? parsed : {};
  if (map[resolved] === true) return;
  map[resolved] = true;
  fs.mkdirSync(path.dirname(trustFile), { recursive: true });
  fs.writeFileSync(trustFile, JSON.stringify(map, null, 2) + "\n");
  process.stdout.write(`Pre-trusted ${resolved} in ${trustFile}\n`);
}

/** The `provider/model` a pi-flavour build launches on, or nothing when it names no
 *  model of its own — inventing one hands orch a spec no registry can resolve. */
export function settingsDefaultModel(agentDir: string): string | undefined {
  const parsed = readJsonFile(path.join(agentDir, "settings.json"));
  const source = isRecord(parsed) ? parsed : {};
  if (typeof source.defaultModel !== "string" || !source.defaultModel) return undefined;
  const provider = typeof source.defaultProvider === "string" ? source.defaultProvider : "openai-codex";
  return `${provider}/${source.defaultModel}`;
}

/** The slash-commands a pi-shaped CLI answers for each lifecycle verb. */
const PI_LIFECYCLE_TEXT: Record<LifecycleVerb, string> = {
  reset: "/new",
  reload: "/reload",
  restart: "/quit",
};

/** Pick the most descriptive argument value from a pi tool-call block. */
function toolCallArg(block: ToolCallContentBlock): string {
  const args = block.arguments ?? {};
  for (const key of ["command", "path", "file", "filePath", "subject", "query", "pattern", "action"]) {
    const value = args[key];
    if (value != null) return typeof value === "string" ? value : JSON.stringify(value) ?? "";
  }
  const firstKey = Object.keys(args)[0];
  return firstKey === undefined ? "" : `${firstKey}=${String(args[firstKey])}`;
}

/**
 * Map pi's parsed session entries to the shared per-turn view shape, keeping only
 * content-bearing turns (text, tool calls, or tool results) so `orch tail`'s
 * last-N semantics count rendered rows. This is pi's OWN parser output; it must
 * never be applied to a non-pi session.
 */
function piViewEntries(entries: SessionEntry[]): SessionViewEntry[] {
  const items: SessionViewEntry[] = [];
  for (const entry of entries) {
    if (entry.type !== "message" || !entry.message) continue;
    const message = entry.message;
    const timestamp = entry.timestamp;
    if (message.role === "user") {
      const text = blockText(message.content);
      if (text.trim()) items.push({ role: "user", text, timestamp });
    } else if (message.role === "assistant") {
      const text = blockText(message.content);
      if (text.trim()) { items.push({ role: "assistant", text, timestamp }); continue; }
      const calls = (Array.isArray(message.content) ? message.content : []).filter(isToolCallContentBlock);
      if (calls.length) items.push({ role: "assistant", timestamp, toolCalls: calls.map((call) => ({ name: call.name ?? "tool", arg: toolCallArg(call) })) });
    } else if (message.role === "toolResult") {
      items.push({ role: "tool", tool: message.toolName ?? "tool", text: blockText(message.content), isError: message.isError, timestamp });
    }
  }
  return items;
}

/** Verify one shipped bundle is linked into a harness's extension directory and current. */
export function diagnoseExtensionLink(harness: string, extensionDir: string, extension: ExtensionName): CheckResult {
  const id = `${harness}-extensions`;
  const label = `${harness} extensions`;
  const file = `${extension}.js`;
  const source = extensionBundlePath(packageRoot(), extension);
  const destination = path.join(extensionDir, file);

  let bundleMissing = false;
  try { bundleMissing = !fs.statSync(source).isFile(); } catch { bundleMissing = true; }
  let extensionDirMissing = false;
  try { fs.lstatSync(extensionDir); }
  catch (error: unknown) { extensionDirMissing = errnoCode(error) === "ENOENT"; }

  const { stale, fixable } = linkState(source, destination);
  const apply: FixDescriptor = {
    description: extensionDirMissing
      ? `Create missing extension dir and redeploy: ${file}`
      : `Redeploy: ${file}`,
    apply: () => installExtensionLink(harness, extensionDir, extension, { copy: deployedAsCopy(destination) }),
  };
  if (bundleMissing) return {
    id,
    label,
    status: "warn",
    detail: `shipped extension bundle is missing from the install: ${source}; fix: ${reinstallCommand()}`,
  };
  if (!stale) return { id, label, status: "ok", detail: `bundled ${extension} extension is current` };
  return { id, label, status: "fail", detail: `missing or stale: ${file}`, ...(fixable ? { fix: apply } : {}) };
}

/** Whether a linked bundle is out of date, and whether redeploying would repair it. */
function linkState(source: string, destination: string): { stale: boolean; fixable: boolean } {
  let sourcePath: string;
  try { sourcePath = fs.realpathSync(source); }
  catch { return { stale: true, fixable: true }; }
  try {
    if (fs.lstatSync(destination).isSymbolicLink()) {
      const linked = fs.realpathSync(destination) === sourcePath;
      return { stale: !linked, fixable: !linked };
    }
    // A copy deployment (no symlink support) goes stale on every orch update;
    // re-copying the shipped bundle is exactly the repair.
    const copied = computeCodeHash(destination) !== computeCodeHash(source);
    return { stale: copied, fixable: copied };
  } catch (error: unknown) {
    return { stale: true, fixable: errnoCode(error) === "ENOENT" };
  }
}

/** A deployed artifact that is a real file keeps copy mode on redeploy. */
function deployedAsCopy(destination: string): boolean {
  try { return !fs.lstatSync(destination).isSymbolicLink(); }
  catch { return false; }
}

/** Link one prebuilt bundle into a harness's extension directory; never build at runtime. */
export function installExtensionLink(
  harness: string,
  extensionDir: string,
  extension: ExtensionName,
  opts?: ShimInstallOpts,
): void {
  const root = packageRoot();
  process.stdout.write(`${harness} extensions:\n`);
  const bundle = extensionBundlePath(root, extension);
  let bundleAvailable = false;
  try { bundleAvailable = fs.statSync(bundle).isFile(); } catch { /* the throw below names the fix */ }
  if (!bundleAvailable) {
    throw new Error(`shipped extension bundle is missing from the install: ${bundle}; fix: ${reinstallCommand()}`);
  }
  const destination = path.join(extensionDir, `${extension}.js`);
  fs.mkdirSync(extensionDir, { recursive: true });
  fs.rmSync(destination, { recursive: true, force: true });
  const placed = opts?.copy ? (fs.cpSync(bundle, destination, { recursive: true }), "copy") : linkOrCopy(bundle, destination);
  process.stdout.write(`  ${destination} ${placed === "copy" ? "(copy)" : ARROW + " " + bundle}\n`);
}

/** results.jsonl first, then the last assistant entry of the session file. */
function resultFromPresenceOrSession(here: Here, input: PiResultExtractionInput, orchDir: OrchDir): string | undefined {
  const result = presenceEntry(here, orchDir, input.key)?.result;
  if (typeof result === "string" && result.trim()) return result.trim();
  if (!input.sessionPath) return undefined;
  try {
    return parseSession(input.sessionPath).lastAssistant?.trim() ?? undefined;
  } catch {
    return undefined;
  }
}

/** Read a pi-format session tail and map it to orch's shared session-view shape. */
function piSessionView(input: SessionViewInput): SessionView | undefined {
  if (!input.sessionPath) return undefined;
  const data = parseSession(input.sessionPath);
  if (!data.exists) return undefined;
  return {
    model: data.model ?? undefined,
    provider: data.provider ?? undefined,
    thinking: data.thinking ?? undefined,
    task: data.task ?? undefined,
    lastText: data.lastAssistant ?? undefined,
    cost: data.cost,
    tokens: data.tokens,
    turns: data.turns,
    entries: piViewEntries(data.entries),
  };
}

/** pi's flags that keep MCP servers and skills out of a worker. */
const PI_CONTEXT_SWITCHES: ContextSwitches = { mcp: ["--no-mcp"], skills: ["--no-skills"], lead: [] };

/** Build one pi launch composition. Worker routes take the policy's tools and context;
 * the ordinary interactive form remains the bare harness. */
function piLaunchArgv(opts: SpawnOpts, worker: boolean, prompt: string | undefined, thinking?: ThinkingStrategy | null): string[] {
  const argv: string[] = ["pi"];
  if (worker) argv.push(...piToolArgv(opts), ...contextArgv(PI_CONTEXT_SWITCHES, opts));
  argv.push(...bridgeModelArgv(opts));
  if (thinking && opts.thinking !== undefined) argv.push(...thinking.launchArgs(opts.thinking));
  if (prompt !== undefined) argv.push(prompt);
  return argv;
}

/** The roles pi and omp share: both run orch's bridge extension and pi's session format. */
export abstract class PiBridgeAdapter {
  protected abstract readonly resumeFlag: string;
  abstract interactiveArgv(opts: SpawnOpts): readonly string[];
  abstract restrictedInteractiveArgv(opts: SpawnOpts): readonly string[];
  abstract restrictedHeadlessCmd(prompt: string, opts: SpawnOpts): string[];

  readonly workerLaunch = {
    restrictedInteractiveArgv: (opts: SpawnOpts): readonly string[] => this.restrictedInteractiveArgv(opts),
    restrictedHeadlessCmd: (prompt: string, opts: SpawnOpts): string[] => this.restrictedHeadlessCmd(prompt, opts),
  };
  readonly modelControl = { setModel: (request: ModelRequest): AdapterCommand | undefined => this.setModel(request) };
  readonly lifecycleControl = { lifecycleCmd: (verb: LifecycleVerb): { text: string } | undefined => this.lifecycleCmd(verb) };
  readonly sessionView = { readSessionView: (input: SessionViewInput): SessionView | undefined => this.readSessionView(input) };
  /** orch's extension runs in the session and attaches its bridge to orchd. */
  readonly extensions: Extensions = [{ id: "extension", bridge: { takes: ["dispatch", "message", "answer", "model"], asks: "tool" }, hooks: null, supported: null }];
  readonly version = null;
  readonly acp = null;
  readonly server = null;
  get resume() {
    return resumeBy(this, this.resumeFlag);
  }
  readonly settingsFile = null;
  readonly commandGate = true;
  abstract readonly readOnly: ReadOnlyRole;

  /** The presence state the bridge last wrote for this agent. */
  detectState(input: PiStateDetectionInput, here: Here, orchDir: OrchDir): AgentState {
    return agentStateFrom(presenceEntry(here, orchDir, input.key)?.status?.state);
  }

  /** The bridge takes messages; nothing to run. */
  message(_request: MessageRequest): AdapterCommand | undefined {
    return undefined;
  }

  /** The bridge applies model deliveries; nothing to run. */
  setModel(_request: ModelRequest): AdapterCommand | undefined {
    return undefined;
  }

  /** Return the slash-command text for a lifecycle verb. */
  lifecycleCmd(verb: LifecycleVerb): { text: string } | undefined {
    return { text: PI_LIFECYCLE_TEXT[verb] };
  }

  /** Read results.jsonl first, then fall back to the last assistant session entry. */
  extractResult(input: PiResultExtractionInput, here: Here, orchDir: OrchDir): string | undefined {
    return resultFromPresenceOrSession(here, input, orchDir);
  }

  /** Read the session tail and map it to the shared session-view shape. */
  readSessionView(input: SessionViewInput): SessionView | undefined {
    return piSessionView(input);
  }
}

/** Adapter for pi (@earendil-works/pi-coding-agent), driven through orch's pi-bridge extension. */
export class PiAdapter extends PiBridgeAdapter implements AgentAdapter {
  protected readonly resumeFlag = "--session";
  readonly id = "pi" as const;
  readonly readOnly = { tools: PI_TOOLS };
  readonly install: Prerequisite = { install: everywhere("bun add -g @earendil-works/pi-coding-agent"), needs: ["bun"], signIn: "pi auth" };
  readonly preferredForm = null;
  readonly skillsDir = null;

  /** pi exposes a neutral CLI flag for launch-time thinking effort. */
  readonly thinking: ThinkingStrategy = {
    launchArgs: (level: ThinkingLevel): readonly string[] => ["--thinking", level],
    set: (_level: ThinkingLevel): void => {
      // Running-session changes are delivered by the pi bridge's control plane.
    },
  };

  /** pi exports these into every subprocess of an interactive session. */
  readonly sessionEnvMarker = HARNESS_SESSION_ENV.pi.marker;
  readonly sessionIdEnv = HARNESS_SESSION_ENV.pi.sessionId;

  readonly workspaceTrust = { preTrustWorkspace: (cwd: string, getenv: Machine["getenv"]): void => this.preTrustWorkspace(cwd, getenv) };
  readonly shim = {
    installShim: (orchDir: OrchDir, _settings: OrchSettings, _logger: Logger, getenv: Machine["getenv"], opts?: ShimInstallOpts): void => this.installShim(orchDir, getenv, opts),
    diagnoseShim: (orchDir: OrchDir, _settings: OrchSettings, _logger: Logger, getenv: Machine["getenv"]): CheckResult => this.diagnoseShim
      ? this.diagnoseShim(orchDir, getenv)
      : { id: "pi-extensions", label: "pi extensions", status: "skip", detail: "pi integration shim disabled" },
  };
  readonly defaultModel = { defaultModelString: (getenv: Machine["getenv"]): string | undefined => this.defaultModelString(getenv) };
  readonly models = { listModels: (catalogue: ModelCatalogue): readonly HarnessModel[] => parsePiModelsOutput(catalogue.read("pi", PI_MODELS_ARGV)) };
  readonly modelWarm = { warmModels: (catalogue: ModelCatalogue): Promise<void> => catalogue.warm("pi", PI_MODELS_ARGV) };
  /** pi has no launch flag for it: orch's bridge reads the table each turn, for the model the
   *  session runs now, and compacts the session itself. */
  readonly compaction = { envNames: [], launch: (): CompactionLaunch => NO_COMPACTION };

  /** Start pi directly in an interactive backend session. Worker options use the same
   * composition as restricted launches, so tile/spawn cannot silently drop extensions. */
  interactiveArgv(opts: SpawnOpts): readonly string[] {
    return piLaunchArgv(opts, opts.workers !== undefined, undefined, this.thinking);
  }

  /** Start pi as an orch worker: orch's bridge always, plus whatever extensions
   * and tools the worker policy admits. */
  restrictedInteractiveArgv(opts: SpawnOpts): readonly string[] {
    return piLaunchArgv(opts, true, undefined, this.thinking);
  }

  /** Start pi with the initial prompt for headless runs. */
  headlessCmd(prompt: string, opts: SpawnOpts): string[] {
    return piLaunchArgv(opts, opts.workers !== undefined, prompt, this.thinking);
  }

  /** Start headless pi under the same worker policy as an interactive pi worker. */
  restrictedHeadlessCmd(prompt: string, opts: SpawnOpts): string[] {
    return piLaunchArgv(opts, true, prompt, this.thinking);
  }

  /** Verify the extension link and bundle written by installShim. */
  diagnoseShim(_orchDir: OrchDir, getenv: Machine["getenv"]): CheckResult {
    return diagnoseExtensionLink(this.id, piExtensionDir(getenv), PI_EXTENSION);
  }

  /** Pre-trust cwd in pi's trust store, so its first launch there does not block. */
  preTrustWorkspace(cwd: string, getenv: Machine["getenv"]): void {
    writeTrustEntry(path.join(piAgentDir(getenv), "trust.json"), cwd);
  }

  /** Read pi's persisted default model from its agent folder's settings.json. */
  defaultModelString(getenv: Machine["getenv"]): string | undefined {
    return settingsDefaultModel(piAgentDir(getenv));
  }

  /** Link the prebuilt bridge bundle into pi's extension directory. */
  installShim(_orchDir: OrchDir, getenv: Machine["getenv"], opts?: ShimInstallOpts): void {
    installExtensionLink(this.id, piExtensionDir(getenv), PI_EXTENSION, opts);
  }
}

/** pi's tool-gating tokens for one worker; pi spells the built-ins switch --no-builtin-tools. */
function piToolArgv(opts: SpawnOpts): string[] {
  return toolPolicyArgv("--no-builtin-tools", opts.workers, opts.tools);
}

/** A pi-shaped CLI's model tokens: `--model` selects the session's model, `--models` fills its Ctrl+P cycle. */
export function bridgeModelArgv(opts: SpawnOpts): string[] {
  return modelSelectionArgv({ model: "--model", cycle: "--models" }, opts);
}

/** Shared pi adapter instance for command wiring. */
export const piAdapter = new PiAdapter();

import type { AgentState } from "../agent-state.ts";
import type { Logger, OrchDir } from "./core.ts";
import type { ThinkingLevel, WorkerPolicy } from "./policy.ts";
import type { CheckResult } from "./doctor.ts";
import type { OrchSettings } from "./settings.ts";
import type { BridgeAction } from "../protocol/bridge.ts";
import type { HostOs } from "./host.ts";
import type { HeldSessionDriver } from "./held-session.ts";
import type { FormId } from "./form.ts";
import type { ToolVocabulary } from "../policy/read-only.ts";
import type { SessionView } from "../protocol/shapes/session.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { Here } from "../protocol/shapes/host.ts";
import type { Machine } from "../machine.ts";

/** The closed adapter-id set, importable without pulling any provider code. */
export const ADAPTER_IDS = ["pi", "omp", "claude", "codex", "opencode"] as const;

/** Agent CLIs supported by orch. */
export type AdapterId = (typeof ADAPTER_IDS)[number];

/** Session-lifecycle verbs an adapter may declare a native mechanism for. */
export const LIFECYCLE_VERBS = ["reset", "reload", "restart"] as const;

export type LifecycleVerb = (typeof LIFECYCLE_VERBS)[number];

/** What a harness needs to run a read-only agent. */
export interface ReadOnlyRole {
  /** The harness's names for the tools such an agent can keep. */
  readonly tools: ToolVocabulary;
}

/** Inputs shared by interactive and detached spawn commands. */
export interface SpawnOpts {
  /** Presence key to associate with the spawned session, when already allocated. */
  readonly key?: string;
  /** Working directory in which the agent CLI must start. */
  readonly cwd?: string;
  /** Model specification selected for the session, when supported. */
  readonly model?: string;
  /** Independent thinking effort selected for the session, when supported. */
  readonly thinking?: ThinkingLevel;
  /** The model allowlist the harness cycles in its own picker. Empty allows every model. */
  readonly allowedModels?: readonly string[];
  /** Directory containing orch's presence protocol files. */
  readonly orchDir?: OrchDir;
  /** Additional environment values required by the adapter process. */
  readonly env?: Readonly<Record<string, string>>;
  /** Explicit worker tool allowlist, when the launcher applies one. */
  readonly tools?: string;
  /** What this worker may load; the adapter maps it onto its harness's flags. */
  readonly workers?: WorkerPolicy;
  /** True for a worker: the adapter keeps its harness's own lead tools out of the session. */
  readonly worker?: boolean;
  /** The id of the extension the session runs; absent, the harness's default. */
  readonly extension?: string;
}

/** Native process/session information an adapter may use to classify state. */
export interface StateDetectionInput {
  /** Latest adapter-native output, if state is reported in a stream or log. */
  readonly output?: string;
  /** Exit status when the process has terminated. */
  readonly exitCode?: number;
  /** Termination signal, when the process was signalled. */
  readonly signal?: string;
}

/** Request passed to an adapter's message mechanism. */
export interface MessageRequest {
  /** Target presence key or adapter-native session identifier. */
  readonly key: string;
  /** Text to deliver to the running agent. */
  readonly text: string;
  /** Outbox id used to acknowledge delivery. */
  readonly id?: string;
  /** Session options needed by resume- or keys-based delivery. */
  readonly opts?: SpawnOpts;
}

/** Request passed to an adapter when switching a live session's model. */
export interface ModelRequest {
  /** Target presence key or adapter-native session identifier. */
  readonly key: string;
  /** Model specification to switch the running session to. */
  readonly model: string;
  /** Dispatcher request id the agent must echo into its control outcome. */
  readonly id: string;
}

/** A command a backend can execute on an adapter's behalf. */
export interface AdapterCommand {
  /** Executable and arguments, without shell quoting. */
  readonly argv: readonly string[];
  /** Optional text to write to the command's standard input. */
  readonly stdin?: string;
}

/** Options for adapter shim installation during setup. */
export interface ShimInstallOpts {
  /** Copy shim artifacts instead of symlinking them. */
  readonly copy?: boolean;
}

/** Native output supplied to an adapter for final-result extraction. */
export interface ResultExtractionInput {
  /** Complete adapter-native output, when available. */
  readonly output?: string;
  /** Path to a native session transcript, when the adapter exposes one. */
  readonly sessionPath?: string;
}



/** Input to an adapter's session-tail read. */
export interface SessionViewInput {
  /** Path to the adapter-native session/transcript file, when one exists on disk. */
  readonly sessionPath?: string;
  /** Native process output captured in memory, when no on-disk session path applies. */
  readonly output?: string;
}


export interface ThinkingStrategy {
  /** Translate orch's neutral level into this harness's launch vocabulary. */
  launchArgs(level: ThinkingLevel): readonly string[];
  /** Apply a level to a running session where the harness supports it. */
  set(level: ThinkingLevel): void;
}

export interface WorkerLaunchRole {
  restrictedInteractiveArgv(opts: SpawnOpts): readonly string[];
  restrictedHeadlessCmd(prompt: string, opts: SpawnOpts): string[];
}

export interface ModelControlRole {
  /** Returns the command that retargets the model, or undefined when the harness's bridge applies the model delivery instead. */
  setModel(request: ModelRequest): AdapterCommand | undefined;
}

export interface LifecycleControlRole {
  lifecycleCmd(verb: LifecycleVerb): { text: string } | undefined;
}

export interface SessionViewRole {
  readSessionView(input: SessionViewInput): SessionView | undefined;
}

export interface WorkspaceTrustRole {
  preTrustWorkspace(cwd: string, getenv: Machine["getenv"]): void;
}

export interface ShimRole {
  installShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"], opts?: ShimInstallOpts): void | Promise<void>;
  diagnoseShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): CheckResult | Promise<CheckResult>;
}

/** A harness file orch builds from its settings, kept in step as the settings change. */
export interface SettingsFileRole {
  /** Rewrite the file when it no longer matches the settings: the path written, or null when it matched. */
  sync(orchDir: OrchDir, settings: OrchSettings, getenv: Machine["getenv"]): string | null;
}

export interface DefaultModelRole {
  defaultModelString(getenv: Machine["getenv"]): string | undefined;
}

/** A harness's model listing: stored on disk per orch dir, cached in memory for one process.
 * Built once at the composition root and carried on Services. */
export interface ModelCatalogue {
  /** The stored answer for `bin argv`, re-queried in the background once stale; only a command
   * never asked before makes the caller wait. Empty string when the harness cannot answer.
   * `stdin` is written to the command for a harness that answers a request, not a flag. */
  read(bin: string, argv: readonly string[], stdin?: string): string;
  /** Start a background query unless a fresh answer is already stored. Silent on failure. */
  warm(bin: string, argv: readonly string[], stdin?: string): Promise<void>;
  /** Forget every answer, in memory and on disk, so the next read asks the harnesses again. */
  forget(): void;
}

export interface ModelCatalogueRole {
  listModels(catalogue: ModelCatalogue, getenv: Machine["getenv"]): readonly HarnessModel[];
}

export interface ModelWarmRole {
  warmModels(catalogue: ModelCatalogue): Promise<void>;
}

/** The harness has a binding that speaks the Agent Client Protocol over its stdio. orchd
 *  starts the binding on pipes and drives it as the agent's `acp` form. */
export interface AcpRole {
  /** The binding's executable and its arguments, never a shell line. */
  argv(opts: SpawnOpts): readonly string[];
  /** Environment the binding needs on top of the launch environment. */
  env(opts: SpawnOpts): Readonly<Record<string, string>>;
  /** True when the binding and the harness's own terminal program read one session store, so
   *  a restart in the other form resumes the conversation by session id. */
  readonly sharesSessions: boolean;
  /** How setup installs the binding when its executable is missing. */
  readonly install: Prerequisite;
}

/** Build a terminal launch that continues a harness-native session. */
export interface ResumeRole {
  argv(opts: SpawnOpts, sessionId: string): readonly string[];
}

/** The harness runs orch's bridge: it attaches to orchd at start and applies deliveries
 * pushed down that link. `takes` lists the actions this bridge applies. */
export interface BridgeRole {
  readonly takes: readonly BridgeAction[];
  /** How the agent asks its orch: through the `orch_ask` tool, or as the last line of its turn. */
  readonly asks: "tool" | "turn";
}

/** What a harness reports from hooks inside its session: `start` is its status as the session
 *  starts, so a spawn can wait for it; `prompt` is each prompt it takes (`report-prompt`), which
 *  acks text typed into its input and answers a question that ended its turn. */
export type HookReport = "start" | "prompt";

/** The harness reports presence from hooks it runs inside the session. */
export interface HookReportRole {
  readonly reports: readonly HookReport[];
}

/** One way a harness's session reports to orch and takes its deliveries: a bridge link, hooks, or neither. */
export interface ExtensionRole {
  readonly id: string;
  readonly bridge: BridgeRole | null;
  readonly hooks: HookReportRole | null;
  /** The versions of its harness this extension runs on, in `versionInRange`'s grammar. A floor and
   *  never a ceiling. Null when every version runs it. */
  readonly supported: string | null;
}

/** Reporting the installed version of a harness whose extensions state a floor. */
export interface HarnessVersionRole {
  /** Null when the harness is not installed or does not say. `timeoutMs` bounds the command that asks it. */
  installed(timeoutMs: number, getenv: Machine["getenv"]): string | null;
}

/** The extensions a harness offers, newest first: a launch runs the first one the installed harness is new enough for. */
export type Extensions = readonly [ExtensionRole, ...ExtensionRole[]];

/** What a launch adds so its session compacts at the configured point. */
export interface CompactionLaunch {
  readonly env: Readonly<Record<string, string>>;
  readonly args: readonly string[];
}

/** The harness takes a context size, in tokens, at which a session compacts. `points` is this
 *  harness's model-to-tokens table; a model with no entry keeps the harness default. */
export interface CompactionRole {
  /** Every env name `launch` can write, so a relaunch into a running shell can remove the ones it no longer sets. */
  readonly envNames: readonly string[];
  launch(points: Readonly<Record<string, number>>, model: string | undefined): CompactionLaunch;
}

export interface AgentAdapter {
  /** Stable adapter id recorded in the spawn registry and presence status. */
  readonly id: AdapterId;
  /** How setup installs this harness and signs it in. */
  readonly install: Prerequisite;
  /** The form this harness runs in when neither the spawn nor `defaults.forms` names one;
   *  null lets the backend pick its native form. */
  readonly preferredForm: FormId | null;
  /** The directory this harness reads skills from when it does not read the shared store;
   *  null when it reads the store. */
  readonly skillsDir: string | null;
  /** Harness-specific thinking control, absent when that harness exposes none. */
  readonly thinking: ThinkingStrategy | null;
  /** Complete worker launch commands, absent when this harness cannot restrict workers. */
  readonly workerLaunch: WorkerLaunchRole | null;
  /** Complete running-session model control, absent when unsupported. */
  readonly modelControl: ModelControlRole | null;
  /** Complete lifecycle command control, absent when unsupported. */
  readonly lifecycleControl: LifecycleControlRole | null;
  /** Native session-tail reader, absent when this harness has no native transcript. */
  readonly sessionView: SessionViewRole | null;
  /** Trust-store preparation, absent when this harness has no trust store. */
  readonly workspaceTrust: WorkspaceTrustRole | null;
  /** Integration install and diagnosis, absent when this harness has no shim. */
  readonly shim: ShimRole | null;
  /** A file built from orch's settings, absent when this harness has none. */
  readonly settingsFile: SettingsFileRole | null;
  /** Persisted default model reader, absent when this harness has none. */
  readonly defaultModel: DefaultModelRole | null;
  /** Harness model catalogue, absent when it exposes no catalogue. */
  readonly models: ModelCatalogueRole | null;
  /** Background catalogue warm-up, absent when listing is synchronous. */
  readonly modelWarm: ModelWarmRole | null;
  /** Launch-time compaction point, absent when the harness takes none and keeps its own default. */
  readonly compaction: CompactionRole | null;
  /** How a session of this harness reports to orch; `defaults.extensions` picks one per spawn. */
  readonly extensions: Extensions;
  /** The installed harness's version, absent when no extension of this harness states a floor. */
  readonly version: HarnessVersionRole | null;
  readonly acp: AcpRole | null;
  /** The harness runs its own server, which orchd starts and drives over its API in the `server` form. */
  readonly server: HeldSessionDriver | null;
  readonly resume: ResumeRole | null;
  /** True when this harness's extension asks orchd's tool gate before each shell command runs. */
  readonly commandGate: boolean;
  /** How this harness runs a read-only agent, or null when its extension has no site that can refuse a tool call. */
  readonly readOnly: ReadOnlyRole | null;
  /**
   * Env var this harness's interactive session exports into its subprocesses,
   * letting orch name the session KIND a spawn came from when the caller is not
   * itself an orch agent. Absent when the harness exports none.
   */
  readonly sessionEnvMarker?: string;
  /**
   * Env var carrying this harness's per-session id, when its sessions export
   * one. It is what tells two sessions of the same harness apart — without it a
   * spawn is attributed to the harness kind, never to one session.
   */
  readonly sessionIdEnv?: string;
  /**
   * Env var carrying the PID of this harness's own session process, when its
   * sessions export one. It is what makes a session's orch identity stable: the
   * `orch` CLI is short-lived and its parent is whatever shell the harness ran
   * it from, so `process.ppid` names a different process on every invocation.
   * Absent when the harness exports none - such a session simply has no stable
   * identity, and orch must never guess one from a harness id.
   */
  readonly sessionPidEnv?: string;
  /** The interactive launch as RAW argv: the executable first, then unquoted arguments. Each backend quotes it for its own shell, or a plexer that starts the harness itself takes it as is. */
  interactiveArgv(opts: SpawnOpts): readonly string[];
  /** Build argv for a detached backend, including the initial prompt. */
  headlessCmd(prompt: string, opts: SpawnOpts): string[];
  /** Translate native process/session signals into a presence-protocol state. */
  detectState(input: StateDetectionInput, here: Here, orchDir: OrchDir): AgentState;
  /** Build the command that puts text in front of a running agent, or undefined when its bridge or typed input carries it. */
  message(request: MessageRequest): AdapterCommand | undefined;
  /** Extract the final assistant text that should be written to `results.jsonl`. */
  extractResult(input: ResultExtractionInput, here: Here, orchDir: OrchDir): string | undefined;
}

/** One install command per host OS. Windows commands are PowerShell; the others are sh. */
export type InstallCommands = Readonly<Partial<Record<HostOs, string>>>;

/** What one provider id needs to be usable, keyed by its real id. `docsUrl` is the manual
 *  path for a host with no install command; `signIn` matters because installed is not usable. */
export interface Prerequisite {
  install?: InstallCommands;
  docsUrl?: string;
  needs?: readonly string[];
  signIn?: string;
  /** Setup preselects it and offers its install, whether or not it is on PATH. */
  recommended?: boolean;
}

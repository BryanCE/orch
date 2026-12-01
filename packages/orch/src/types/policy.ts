// Type-only: `keyof typeof` over a runtime binding, erased at compile time, so
// this creates no runtime edge out of the types layer.
import type { VOCABULARY } from "../policy/vocabulary.ts";
import type { CompactionTable, OrchSettings } from "./settings.ts";
import type { ReadOnly } from "../policy/read-only.ts";
import type { AgentAdapter } from "./adapter.ts";

export interface WallDecision {
  allowed: boolean;
  reason?: string;
}

export type SpaceResolver =
  | Readonly<Record<string, string>>
  | ((id: string) => string | null | undefined);

/**
 * Whether one agent belongs to the calling session, by provenance or by its
 * current lease. Every value is a normalized `agents.id`; a live FOREIGN lease
 * always excludes the agent, even one this session spawned.
 *
 * One input shape because there is one question: `orch events` asks it per
 * streamed transition and `orch status` asks it per row, and two copies of the
 * rule would be two answers to "is this mine".
 */
export interface AgentScopeInput {
  /** `--all`: widen from what I own to every agent in my space. Never past
   *  it — the space ceiling is checked separately and no flag lifts it. */
  spaceWide: boolean;
  mineAddress: string | undefined;
  leaseOwner: string | null;
  recordSpawnedBy?: string;
}

/**
 * How a listing command was scoped: `auto` is the default and resolves from the
 * caller's identity — an orch sees the agents it drives, a human shell sees the
 * whole fleet — while `mine` and `any` are the caller saying so explicitly.
 */
export type CallerScopeChoice = "auto" | "mine" | "any";

/** A resolved scope: whether the ownership filter applies, and the address it
 *  matches against. A `mine` scope with no address matches nothing, which is the
 *  honest answer for a caller that owns nothing. */
export interface ResolvedCallerScope {
  mine: boolean;
  address: string | undefined;
}

/** Thinking efforts orch's ladder token may name after the model id. */
export const THINKING_LEVELS = ["off", "minimal", "low", "medium", "high", "xhigh", "max"] as const;

export type ThinkingLevel = (typeof THINKING_LEVELS)[number];

/** Inputs used to resolve one launch's independent thinking effort. */
export interface ThinkingResolutionInput {
  readonly flag?: unknown;
  readonly modelSuffix?: unknown;
  readonly harness: string;
  readonly settings: Pick<OrchSettings, "defaults">;
}

export type Term = keyof typeof VOCABULARY;

/** A11: orch = pack root, slave = any non-root member. */
export type Role = Extract<Term, "orch" | "slave">;

/** Every role, for a setting that names which roles a rule covers. */
export const ROLES = ["orch", "slave"] as const satisfies readonly Role[];

/**
 * What a spawned worker may use, expressed in orch vocabulary and resolved once here.
 * Adapters translate this policy into their own harness's flags; no adapter decides the
 * policy itself. A worker loads the user's extensions and plugins exactly as the harness
 * finds them: orch adds its own bridge and never chooses what else loads.
 */
/** A harness's own flags that keep one kind of context out of a worker. Empty: the harness has no switch for it. */
export interface ContextSwitches {
  readonly mcp: readonly string[];
  readonly skills: readonly string[];
  /** The flags that keep the harness's own tools for watching other work out of a worker. */
  readonly lead: readonly string[];
}

export interface WorkerPolicy {
  /** Load the user's MCP servers; false launches the worker with none. */
  readonly inheritMcp: boolean;
  /** Load the user's skills; false launches the worker with no skill list in its context. */
  readonly inheritSkills: boolean;
  /** Keep the harness's built-in tools; false restricts to `allowTools` only. */
  readonly builtinTools: boolean;
  /** The exact tool allowlist, or empty for no restriction. Orch's own tools are always in it. */
  readonly allowTools: readonly string[];
  /** Where a worker compacts, by harness and model; a pair with no entry keeps the harness default. */
  readonly compactAtTokens: CompactionTable;
  /** Set for a read-only worker: it keeps the tools that read, and writes only in its output
   *  directory when it has one. Null: the worker has every tool its harness and the settings give it. */
  readonly readOnly: ReadOnly | null;
}

/** The two provenance facts a walk reads; `AgentView` satisfies it structurally. */
export interface ProvenanceNode {
  readonly spawnedBy: string | null;
}
/** Resolve one agent's provenance facts, or nothing when the id is unknown. */
export type ProvenanceLookup = (id: string) => ProvenanceNode | null | undefined;

/** How an agent row came to be: a raw terminal, a harness typed into one, or an `orch spawn`. */
export const CALLER_KINDS = ["operator", "session", "agent"] as const;
export type CallerKind = (typeof CALLER_KINDS)[number];

export type CloseAuthority =
  | { readonly kind: "human" }
  | { readonly kind: "agent"; readonly agentId: string };

/** What one launch runs under, built from its project's settings on the host where its process
 *  starts. Every launch takes it from one place, whatever its form or path. */
export interface LaunchPolicy {
  /** What the worker may load, with compaction points keyed to the models on offer. */
  readonly workers: WorkerPolicy;
  /** The tool allowlist the harness launches under, or undefined for no restriction. */
  readonly tools: string | undefined;
  /** The env the policy sets for this harness and model. */
  readonly env: Readonly<Record<string, string>>;
  /** The quicklist the harness's own picker is given; never a launch gate. */
  readonly preferredModels: readonly string[];
  /** The id of the integration the session runs. */
  readonly integration: string;
  /** True for a worker, as the launch request states it. */
  readonly worker: boolean;
}

/** What a launch states for itself. Everything else comes from its project. */
export interface LaunchRequest {
  readonly adapter: AgentAdapter;
  /** The project directory whose settings the launch runs on. */
  readonly project: string;
  readonly model: string | undefined;
  /** The agent's name, for a refusal. */
  readonly name: string;
  /** Set for a read-only agent: the spawn's request, or the store's for a relaunch. */
  readonly readOnly: ReadOnly | null;
  /** True for a worker: its session leaves out the tools that drive or watch other agents. */
  readonly worker: boolean;
}

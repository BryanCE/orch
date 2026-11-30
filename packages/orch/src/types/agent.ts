// Type-only: `typeof`/`ReturnType` over a runtime binding, erased at compile
// time, so these create no runtime edge out of the types layer.
import type { createAgentPresence } from "../agent/presence.ts";
import type { ReadOnlyGate, ToolVocabulary } from "../policy/read-only.ts";
import type { AgentNotice, BridgeDelivery } from "../shared/bridge-message.ts";
import type { AgentState } from "../agent-state.ts";
import type { ThinkingLevel } from "./policy.ts";
import type { JsonRecord, OrchDir, SessionUsage } from "./core.ts";
import type { ResultReport, StatusPatch } from "./presence.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "../daemon/client/protocol.ts";

/**
 * The harness surface orch's in-agent control plane runs against.
 *
 * This is orch's OWN port, not any harness's API: nothing here imports a harness
 * package, so `src/agent/**` typechecks, bundles and runs with none of them
 * installed. Each harness's composition root (`extensions/<harness>/index.ts`)
 * imports its own package's types and hands its live API in — each such harness
 * satisfies this structurally, and a build that stops satisfying it fails in its
 * own directory rather than silently degrading the shared plane.
 *
 * It is deliberately the SUBSET the control plane actually uses. Widening it to
 * mirror a harness's full ExtensionAPI would re-couple every consumer to whichever
 * harness the extra members were copied from.
 */

/** A model as the harness's own registry hands it back; orch reads two fields and never constructs one. */
export interface HarnessResolvedModel {
  readonly provider: string;
  readonly id: string;
}

/** The session file, id, and message branch orch reconciles presence against. */
export interface HarnessSessionManager {
  getSessionFile(): string | undefined;
  getSessionId(): string | undefined;
  getBranch(): readonly unknown[];
}

/** How much of the model's context window the current session occupies. */
export interface HarnessContextUsage {
  readonly tokens?: number;
  readonly percent?: number;
}

/** The harness's own model registry, keyed the way that harness names models. */
export interface HarnessModelRegistry {
  find(provider: string, id: string): HarnessResolvedModel | undefined;
}

/** Per-invocation UI methods the control plane uses. */
export interface HarnessUi {
  notify(message: string, level: "info" | "warning" | "error"): void;
  setStatus(key: string, text: string | undefined): void;
  setWidget(key: string, content: string[] | undefined): void;
}

/** Shared event bus the plexer HUD may subscribe to. */
export interface HarnessEventBus {
  on(channel: string, handler: (data: unknown) => void): unknown;
}

/** Callbacks for a compaction the harness runs without the caller awaiting it. */
export interface HarnessCompactOptions {
  readonly onComplete?: () => void;
  readonly onError?: (error: Error) => void;
}

/** Per-invocation state the harness passes to every handler. */
export interface HarnessContext {
  readonly hasUI: boolean;
  readonly model?: HarnessResolvedModel;
  readonly sessionManager: HarnessSessionManager;
  readonly modelRegistry: HarnessModelRegistry;
  readonly ui: HarnessUi;
  isIdle(): boolean;
  getContextUsage(): HarnessContextUsage | undefined;
  /** Start a compaction now; absent when the harness exposes none to extensions. */
  compact?(options: HarnessCompactOptions): void;
}

/** A handler bound to one harness event; the event payload is validated by its reader. What it returns goes back to the harness, which reads it for the events it lets a handler answer. */
export type HarnessEventHandler = (event: unknown, ctx: HarnessContext) => unknown;

/** A slash-command handler; `args` is the raw text after the command name. */
export type HarnessCommandHandler = (args: string | undefined, ctx: HarnessContext) => void | Promise<void>;

/** A tool the control plane registers into the agent's own toolset. */
export interface HarnessTool {
  readonly name: string;
  readonly label?: string;
  readonly description: string;
  readonly promptSnippet?: string;
  readonly promptGuidelines?: readonly string[];
  readonly parameters: unknown;
  execute(
    toolCallId: string,
    params: never,
    signal: AbortSignal | undefined,
    onUpdate: unknown,
    ctx: HarnessContext,
  ): unknown;
}

/** The harness API surface the control plane binds to. */
export interface HarnessApi {
  on(event: string, handler: HarnessEventHandler): void;
  registerTool(tool: HarnessTool): void;
  registerCommand(name: string, options: { description?: string; handler: HarnessCommandHandler }): void;
  sendUserMessage(content: string, options?: { deliverAs?: "steer" | "followUp" }): void;
  setModel(model: HarnessResolvedModel): Promise<boolean> | void;
  getThinkingLevel(): ThinkingLevel | undefined;
  setThinkingLevel(level: ThinkingLevel, persist?: boolean): void;
  readonly events: HarnessEventBus;
}

/**
 * What one harness build calls itself and calls its settle signal.
 *
 * The settle event is the run's real "done" — it fires only when the harness will
 * not auto-continue (no retry or compaction pending), unlike `agent_end`. Each
 * harness spells it its own way and emits only its
 * own; the name belongs to the harness's composition root, never to shared code.
 */
export interface HarnessIdentity {
  /** Adapter id stamped into status.json so orch knows which harness answered. */
  readonly agentId: string;
  /** Event name this build fires when a run settles. */
  readonly settleEvent: string;
  /** The harness's own names for the tools a read-only agent can keep. */
  readonly tools: ToolVocabulary;
}

/** What a composition root gets back: this session's own orch identity for its seat. */
export interface HarnessBridge {
  /** This session's presence key, once issued by orchd; the orchestrator seat keys its
   *  identity wall on this. */
  ownKey: () => string | undefined;
  /** True when orch launched this session as a worker. */
  readonly worker: boolean;
}

export interface PeerSummary {
  key: string;
  /** Display name stamped at launch (or by the plexer); the human spelling of this peer. */
  name?: string;
  /** Harness this peer runs. */
  harness?: string;
  space: string | null;
  state: string;
  /** Ownership, and ownership only: the LIVE lease on this
   *  agent. Without it the compact listing an agent actually reads shows an
   *  unleased peer as ordinary live work belonging to whoever is looking. */
  drive: DriveState;
  /** True on the row that is the CALLER's own spawner — the reply target. */
  isSpawner?: true;
  /** Who spawned this peer, so the whole fleet graph is readable from any seat. */
  spawnedBy?: string;
  spawnedByLabel?: string;
  worktree?: string;
  branch?: string;
  model?: string;
  task?: string;
  lastText: string;
  cost?: number;
  updatedAt?: string;
}

/** One sibling agent as orchd's peer view reports it. */
export interface Peer {
  key: string;
  name: string;
  harness: string;
  spawnedBy: string | null;
  spawnedByName: string | null;
  worktree: string | null;
  branch: string | null;
  status: JsonRecord | null;
  result: string | null;
}

export interface PeerResolutionError {
  error: string;
}

export interface PeerResolutionPeer {
  peer: Peer;
}

export type PeerResolution = PeerResolutionError | PeerResolutionPeer;

export interface BridgeToolResult {
  content: [{ type: "text"; text: string }];
  details: undefined;
}

export interface AssistantMessageLike {
  role: string;
  content: unknown;
  usage?: SessionUsage;
  stopReason?: string;
  errorMessage?: string;
}

/**
 * State-change payload handed to the composition root's notification sink.
 * Declared here, not imported from a backend, so the harness never depends on
 * which plexer (if any) delivers it.
 */
export interface BridgeNotification {
  key: string;
  space?: string;
  agent: string | null;
  tab: string | null;
  model: string | null;
  oldState: AgentState;
  newState: AgentState;
  task?: string;
  cost?: number;
  ts: string;
  lastError?: string;
}

export type BridgeNotifier = (event: BridgeNotification) => void;

export interface AgentPresenceOptions {
  harness: HarnessApi;
  /** Which harness build this session is, and what it calls its settle signal. */
  identity: HarnessIdentity;
  /** Bridge code hash stamped into status.json for the doctor staleness check. */
  extensionHash: string;
  /** Daemon-socket client: delivery acknowledgements and control outcomes. */
  daemon: DaemonLink;
}

/** The live presence binding returned by {@link createAgentPresence}. */
export type AgentPresence = ReturnType<typeof createAgentPresence>;

/** What a reader is told about who drives an agent. `owner` is the human
 *  spelling for both cases, so no renderer has to compose the sentence. */
export interface DriveState {
  kind: "leased" | "unleased";
  owner: string;
  mine: boolean;
}

export interface DriveStateOptions {
  directory?: OrchDir;
  /** Raw agents.id for the caller, supplied by the current session identity. */
  currentOrchId?: string | null;
}

export interface AgentToolsOptions {
  presence: AgentPresence;
  daemon: DaemonLink;
  /** Which harness build this session is, and what it calls its settle signal. */
  identity: HarnessIdentity;
  /** Delivers a state-change notification (wired to the plexer HUD, if any). */
  notify: BridgeNotifier;
  /** Refreshes this agent's pane/tab labels and writes status when they apply. */
  refreshLabels: () => Promise<void>;
  /** The gate this session runs behind when it was launched read-only, or null. */
  readOnly: ReadOnlyGate | null;
  /** True when orch launched this session as a worker: it gets no tool that drives or watches other agents. */
  worker: boolean;
}

/** What an agent did with one control command. */
export interface ControlOutcome {
  id: string;
  command: string;
  requested: JsonRecord;
  applied?: { model: string; thinking?: ThinkingLevel };
  /** Absent means the command applied. */
  error?: string;
}

/** A {@link ControlOutcome} carrying the key of the agent that produced it. */
export interface ControlOutcomeReport extends ControlOutcome {
  key: string;
}

/** The agent's live link to orchd for requests, deliveries, and acknowledgements. */
export interface DaemonLink {
  isAcked(id: string): boolean;
  markAcked(id: string): void;
  identify(harness: string, sessionToken?: string): Promise<string | undefined>;
  /** Asks orchd a question; `undefined` when the daemon is absent, unreachable,
   *  or refused the call. */
  ask<M extends RpcMethod>(method: M, params: ParamsOf<M>): Promise<ResultOf<M> | undefined>;
  /** Open the persistent link and announce this agent. Deliveries arrive on onDelivery
   *  until detach(). Reconnects on its own; never throws. When orchd does not know the
   *  key, it calls onUnknownKey if given, and otherwise re-sends the attach. */
  attach(key: string, onDelivery: (delivery: BridgeDelivery) => void, onUnknownKey?: () => void): void;
  /** Close the link and stop reconnecting. */
  detach(): void;
  /** True while a link is open and attached. */
  attached(): boolean;
  /** Posts the ack to orchd; false means the caller should use the one-shot request. */
  postAck(id: string): Promise<boolean>;
  /** Publishes a question to orchd over the live link, falling back to one-shot RPC. */
  postQuestion(notice: AgentNotice): Promise<void>;
  /** Reports a control outcome to orchd, which replies to whoever is waiting. */
  postControlOutcome(report: ControlOutcomeReport): Promise<boolean>;
  /** Reports this agent's current status to orchd. */
  reportStatus(key: string, patch: StatusPatch): Promise<boolean>;
  /** Reports this agent's settled result to orchd. */
  reportResult(key: string, result: ResultReport): Promise<boolean>;
}

export type ResolvedModel = NonNullable<HarnessContext["model"]>;

/** Look up a registry model by bare provider + id; a fresh value each call so a retry sees a just-loaded registry. */
export type FindRegistryModel = (provider: string, id: string) => ResolvedModel | undefined;

export interface ModelControlDeps {
  harness: HarnessApi;
  /** The running agent's context, read fresh so a retry sees a registry that just loaded. */
  context: () => HarnessContext | undefined;
  /** Report the outcome to orchd, which replies to whoever is waiting. */
  reportOutcome: (outcome: ControlOutcome) => Promise<boolean>;
  /** Re-read the applied model into presence state and report the refreshed status. */
  refreshPresence: () => void;
}

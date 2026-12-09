import type { AdapterId, AgentAdapter, HarnessModel, ShimRole } from "./adapter.ts";
import type { Backend, BackendHandle, HomeSubject, SpaceHomeRole, TilePlacement } from "./backend.ts";
import type { CallerKind, LaunchPolicy, ThinkingLevel } from "./policy.ts";
import type { GrantAction } from "./store.ts";
import type { LogLevel, TokenTotals, WorkerCallerContext } from "./core.ts";
import type { DaemonContext } from "./services.ts";
import type { TerminalPreparer } from "./held-session.ts";
import type { AgentWorktree } from "./worktree.ts";
import type { Lane } from "../protocol/lane.ts";
import type { HostIdentity, HostOffline } from "./host.ts";
import type { ResultOf } from "../daemon/client/protocol.ts";
export interface DispatchToAgentOptions {
  raw?: boolean;
  /** The harness whose worker header wraps the prompt; orchd composes it from that adapter. */
  harness?: AdapterId;
  context?: WorkerCallerContext;
  gov?: WriteGovernance;
}

export type DaemonStatus = ResultOf<"daemon-status">;

export interface WriteGovernance {
  steal?: boolean;
  crossSpace?: boolean;
}

export interface LogOptions { since?: number; level?: LogLevel; agent?: string; dispatch?: string; json: boolean; }

/** One model as this command displays it, numbered by its place in the shown list. */
export interface ModelRow {
  index: number;
  spec: string;
  label?: string;
  default: boolean;
  preferred: boolean;
}

/** One harness section: what it launches on, what its own picker cycles, and its catalogue. */
export interface HarnessSection {
  id: AdapterId;
  default?: string;
  preferred: string[];
  models: ModelRow[];
}

/** What the listing was narrowed to. Neither filter reads or writes settings. */
export interface ModelFilters {
  /** Show only the models in that harness's configured quicklist. */
  quicklistOnly: boolean;
  /** Case-insensitive substring matched against both spec and label. */
  search?: string;
}

/** Asks one harness what it can run. Injected so the listing can be exercised without a
 *  harness binary on PATH. */
export type CatalogueReader = (id: AdapterId) => readonly HarnessModel[];

/** The scope flags of `orch queue add`, before any of them is resolved. */
export interface QueueScopeFlags {
  agent?: string;
  pack?: string;
  space?: string;
}

/** What each installed harness launches by default, offers in its own picker, and may launch at all. */
export interface HarnessModelChoices {
  defaults: Partial<Record<AdapterId, string>>;
  preferred: Partial<Record<AdapterId, string[]>>;
  allowed: Partial<Record<AdapterId, string[]>>;
}

/** Boundary answer when the selected environment has no integration role. */
export interface ShimBoundaryAnswer {
  readonly outcome: "answer";
  readonly reason: "no-environment-role";
  readonly exitCode: 0;
  readonly text: string;
}

export interface ShimBoundaryInvocation {
  readonly outcome: "invoke";
  readonly role: ShimRole;
}

export type ShimBoundaryPlan = ShimBoundaryAnswer | ShimBoundaryInvocation;

/** The four IO steps of the closing smoke round-trip, injected so the orchestration is testable
 * without a live daemon, a model, or a real spawn. Each default is a thin wrapper over the same
 * plumbing `orch spawn`/`orch dispatch`/`orch result` use — the smoke reuses those paths, never
 * reimplements them. */
export interface SmokeSteps {
  /** Spawn one headless agent ON the given prompt and return its identity key; throws when none is recorded. */
  spawnHeadless: (cwd: string, prompt: string) => Promise<string>;
  /** Build the trivial prompt the agent is launched on. */
  buildPrompt: () => string;
  /** The agent's result text once it has produced one, else undefined. */
  readResultText: (key: string) => Promise<string | undefined>;
  /** Best-effort teardown of the smoke agent. */
  cleanup: (key: string) => Promise<void>;
  now: () => number;
  sleep: (ms: number) => Promise<void>;
  timeoutMs: number;
}

/** What opening one plexer home for a space or a pack needs. */
export interface OpenHomeRequest {
  readonly services: DaemonContext;
  readonly subject: HomeSubject;
  readonly plexerId: string;
  /** The caller gates on the environment holding a home at all (E13); an
   *  environment that holds none never reaches here. */
  readonly home: SpaceHomeRole;
  readonly cwd: string;
  /** orch's own name for the thing being grouped. It is MARKED before it reaches
   *  the plexer; the plexer never sees a bare directory basename. */
  readonly label: string;
  readonly env?: Readonly<Record<string, string>>;
  /** The approved action this home opens on, spent by orchd when it records the
   *  home. Absent for a home nobody had to approve. */
  readonly grant?: GrantAction;
  /** The agent the caller resolved to, which spends the approval; null for one with no row. */
  readonly actor: string | null;
}

export interface AgentFlags {
  adapterFlag?: string;
  backendFlag?: string;
  modelFlag?: string;
  thinkingFlag?: string;
}

export interface CreatedAgent {
  key: string;
  handle: string;
  name: string;
  /** The directory the agent works in. */
  cwd: string;
  /** Its worktree branch, or null when it runs in the checkout it was launched from. */
  branch: string | null;
}

export interface TabSpawnSpec {
  /** Opens the agent's session first when its harness's terminal program attaches to a server orchd holds. */
  prepareTerminal: TerminalPreparer;
  form: import("./form.ts").FormId;
  backend: Backend;
  adapter: AgentAdapter;
  adapterId: AdapterId;
  name: string;
  cwd: string;
  /** The agent's project directory, which reaches it as ORCH_PROJECT. */
  project: string;
  /** orch's own grouping (A7: user-created and OPTIONAL). Null means the agent is
   *  filed in no space — a missing axis, never a sentinel string (Rule 11). */
  space: string | null;
  /** The plexer's coordinate the pane opens in (E10). Orch's space is never
   *  handed to the plexer; absent means the plexer places it on its own default. */
  workspace?: string;
  group: string;
  model: string;
  /** Thinking effort selected for this launch. */
  thinking?: ThinkingLevel;
  /** What the agent launches under, built from its project where it runs (`prepareLaunch`). */
  launch: LaunchPolicy;
  /** Where the agent lands in the group, from the tiling planner. */
  placement?: TilePlacement;
  /** Existing place to launch into (a fresh group's root). */
  intoHandle?: BackendHandle;
  /** The identity already stamped into `intoHandle`'s environment when the place
   *  was opened ahead of the launch. ONE key per agent: that env and the record
   *  must name the same id, so a pre-opened place hands its key in rather than
   *  letting the launch mint a second one. */
  key?: string;
  env?: Readonly<Record<string, string>>;
  worktree?: AgentWorktree;
  /** The queue lane the agent drains; null for no lane. */
  lane: Lane | null;
  /** The launching agent's id; null for an unregistered caller. */
  spawner: string | null;
  /** Owner lease for the launched agent. */
  owner: string | undefined;
}

export interface LeasePayload {
  readonly holderId: string;
  readonly holderAlive: boolean;
}

export interface LeaseStatusPayload {
  /** The lease as recorded; a dead holder is still named so the row can say "holder gone". */
  readonly lease: LeasePayload | null;
  /** False means the status key has no corresponding row in agents yet. */
  readonly leaseKnown: boolean;
}

/** One fleet row. Ids only: every name an id stands for is in `FleetNames`, once. */
export interface StatusRow extends LeaseStatusPayload {
  key: string;
  /** Orch-minted id; distinct from every plexer coordinate. */
  agentId?: string | null;
  paneId: string | null;
  /** False for panes orch did not spawn (the orchestrator's own, the user's). */
  managed: boolean;
  readonly owned: boolean;
  /** How the agent row came to be; null for a pane orch holds no row for. */
  kind: CallerKind | null;
  /** When orch made the agent row; null for a pane orch holds no row for. */
  createdAt: number | null;
  /** The process orch keys the agent's liveness on, from the store. */
  pid: number | null;
  name: string | null;
  tab: string | null;
  agent: string | null;
  form: import("./form.ts").FormId | null;
  spawnedBy: string | null;
  worktree: string | null;
  branch: string | null;
  /** Directory the agent works in; the repo boundary a wandering worker crossed. */
  cwd: string | null;
  focused: boolean;
  model: string;
  /** What the AGENT reports about itself through its presence record — the only
   *  field that answers "is the work finished". It moves ahead of `backendStatus`
   *  by design: an agent is done the moment it says so, whatever its pane shows. */
  state: string;
  /** True when no live bridge answered and `state` came from the backend or session. */
  stateFallback: boolean;
  exited: boolean;
  /** False once the agent's pid is gone; the visibility filter's only liveness input. */
  alive: boolean;
  cost: number;
  ctxPercent: number | null;
  task: string | null;
  /** Id of the dispatch the agent reports running; diff against the id `orch
   *  dispatch` printed to prove a pane runs the prompt it was sent. */
  dispatchId: string | null;
  lastText: string | null;
  /** What the MULTIPLEXER reports about the pane the agent runs in. It lags `state`
   *  and is a routing/diagnostic fact, never a completion signal — read `state`. */
  backendStatus: string | null;
  /** Backend that supplied this row, when known. */
  backend: string | null;
  /** True while the agent's bridge holds a link to orchd; null when the row was built
   * without asking the daemon (a local `orch status`). */
  bridgeAttached: boolean | null;
  tokens: TokenTotals | null;
  /** Orch-owned space identity. */
  spaceId?: string | null;
  /** Immutable provenance root (pack) identity. */
  rootAgentId?: string | null;
  /** The host the agent runs on, this machine included. */
  host: HostIdentity;
  /** Set when that host is another machine whose link is down: its agent reads unknown. */
  hostOffline?: HostOffline;
  /** The host whose orchd asked this one to run the agent, by name; null when it was asked
   *  for on this host. */
  askedBy: string | null;
  /** Why the agent ended, as its host recorded it; null while it runs, or when nothing said. */
  endReason: string | null;
}

/** One option row of a catalogue multiselect. */
export interface CatalogueOption {
  value: string;
  label: string;
  hint?: string;
  checked: boolean;
}

export type CataloguePicker = (
  mode: "multiselect" | "autocomplete",
  message: string,
  options: readonly CatalogueOption[],
  maxItems: number,
) => Promise<string[] | null>;

/**
 * Where one spawn puts its fleet. Two DIFFERENT facts, never welded.
 *
 * `space` is orch's own grouping — user-created, optional and never minted from
 * a path. `workspace` is the plexer's coordinate, which orch stores and hands
 * back and never says.
 * Returning one as the other is how `wF` came to be printed as a name a human
 * chose, and how a spawn opened a window the store then refused to file.
 */
export interface SpawnPlacement {
  readonly space: string | null;
  readonly workspace: string | undefined;
  /** A home this fleet has to open before it has anywhere to land. Opening is
   *  the caller's, after the first agent's environment exists: the home's root
   *  place launches that agent, so it is opened under that agent's environment. */
  readonly homeToOpen: HomeToOpen | null;
}

/** A home a fleet is owed and the human's approval to open it. The approval is
 *  checked when placement decides and spent only when the opened home is recorded. */
export interface HomeToOpen {
  readonly subject: HomeSubject;
  readonly grant: GrantAction;
}

/** What deciding a {@link SpawnPlacement} needs. */
export interface SpawnPlacementRequest {
  readonly services: DaemonContext;
  readonly backend: Backend;
  /** The space the caller named, or null. Never invented here. */
  readonly space: string | null;
  /** The agent at the root of this fleet's provenance tree — what
   *  `pack_plexers.pack_id` names. Null when the caller has no agent row yet. */
  readonly packRootId: string | null;
  /** The plexer the caller stands in, or null for a caller in none. orch RECORDS
   *  this at spawn and at registration (Rule 11), so placement reads it as a
   *  fact and probes no process environment of its own. */
  readonly callerPlexer: string | null;
  /** The place the caller is recorded at in that plexer, or null. The fleet
   *  lands in the coordinate holding it. Read from the store like the plexer. */
  readonly callerHandle: string | null;
  /** Opening a home puts a window on the human's screen, so it is asked for.
   *  Passed in rather than called here so the decision stays one function and
   *  the gate stays testable. Throws when not granted, and otherwise
   *  returns the approved action for the open to spend. */
  readonly grantNewHome: () => GrantAction;
}

/** What opening the home a {@link SpawnPlacement} owes needs. */
export interface OpenFleetHomeRequest {
  readonly services: DaemonContext;
  readonly backend: Backend;
  readonly home: HomeToOpen;
  /** The first agent's directory: the home's root place is where it launches. */
  readonly cwd: string;
  /** The directory the home is named after: a workspace called after the repo is
   *  one a human can find, and the tab label names a slice, a different noun. */
  readonly labelDirectory: string;
  /** The first agent's environment. The home's root place launches that agent. */
  readonly env: Readonly<Record<string, string>>;
  /** The agent the spawn's caller resolved to, which spends the approval; null for one with no row. */
  readonly actor: string | null;
}

/** Every lease operation takes the same two options: when it happened, and
 *  whether the caller is deliberately taking the agent from a LIVE orch (C4). */
export interface LeaseOptions {
  readonly now?: number;
  readonly steal?: boolean;
}

export type ReapClassification = "dead" | "held" | "idle";

export type ReapOwnership =
  | { readonly kind: "leased"; readonly holder: string }
  | { readonly kind: "unleased"; readonly reason: "none" | "holder-gone" };

export interface ReapCandidateInput {
  readonly id: string;
  readonly name: string;
  readonly harnessId: string;
  readonly createdAt: number;
  readonly ownership: ReapOwnership;
  readonly processLive: boolean;
}

export interface ReapCandidate extends ReapCandidateInput {
  readonly classification: ReapClassification;
}

/**
 * Everything minted for ONE agent before it has a place: its identity, its
 * worktree and the environment it is placed with.
 *
 * A fresh-tab launch is deliberately phased — mint every identity, create the
 * group, place every agent, then launch every agent — so this is what one agent
 * carries between those phases. `handle` is filled in by the phase that places it
 * and stays undefined when that failed, which costs that agent and never the group.
 */
export interface PreparedAgent {
  readonly name: string;
  readonly cwd: string;
  readonly key: string;
  /** What it launches under, built before any place opened for it. */
  readonly launch: LaunchPolicy;
  readonly env: Readonly<Record<string, string>>;
  readonly worktree: AgentWorktree | undefined;
  handle: BackendHandle | undefined;
}

import { QUESTION_OPTION } from "../bridge.ts";
import { CALLER_KIND, FORM_ID, LIVENESS_STATE } from "../enums.ts";
import { EVENT_LOG_PLACE } from "../event-log-place.ts";
import { PROCESS_INSTANCE } from "./caller.ts";
import { HOST_IDENTITY } from "./host.ts";
import { TOKEN_TOTALS } from "../token-totals.ts";
import { namedId } from "./text.ts";
import { z } from "zod";
import { JSON_VALUE } from "./json.ts";

// Keys mirror ENVIRONMENT_AXES in src/store/agent-view.ts; explicit fields keep
// the required Record keys visible to Zod's inferred output type.
export const AGENT_ENVIRONMENT = z.strictObject({
  plexer: z.string().nullable().describe("The plexer that hosts the agent's place, or null when the agent has no place."),
  handle: z.string().nullable().describe("The plexer's handle for the agent's place, or null when none."),
  space: z.string().nullable().describe("The space the agent runs in, or null when none."),
  worktree: z.string().nullable().describe("The worktree directory the agent runs in, or null when none."),
  branch: z.string().nullable().describe("The git branch checked out in the agent's worktree, or null when none."),
  worktreeBase: z.string().nullable().describe("The base the agent's worktree was created from, or null when none."),
  worktreeProvider: z.string().nullable().describe("The tool that provides the agent's worktree, or null when none."),
  host: HOST_IDENTITY,
  cwd: z.string().describe("The working directory the agent's process starts in."),
}).meta({ id: "AgentEnvironment", description: "Where an agent runs: its plexer, place, space, worktree, branch, host and working directory." });
export type AgentEnvironment = z.infer<typeof AGENT_ENVIRONMENT>;

export const AGENT_HOLDER = z.strictObject({
  orchId: z.string().describe("The id of the orch that holds the agent."),
  since: z.number().describe("When the holder took the agent, as a Unix time in milliseconds."),
});
/** Who holds an agent right now, and since when. `null` is unheld — and an
 *  unheld agent is not a dead one (Rule 11: work survives its spawner). */
export type AgentHolder = z.infer<typeof AGENT_HOLDER>;

export const AGENT_TUNING = z.strictObject({
  model: z.string().nullable().describe("The model the agent is configured to run, or null when none is set."),
  thinking: z.string().nullable().describe("The thinking level the agent is configured with, or null when none is set."),
});
/** How an agent is configured. Not environment: it survives a move. */
export type AgentTuning = z.infer<typeof AGENT_TUNING>;

export const AGENT_STATUS_ROW = z.strictObject({
  agentId: z.string().describe("The id of the agent this status belongs to."),
  state: z.string().describe("The agent's current state as the harness reports it."),
  lastError: z.string().nullable().describe("The last error the agent reported, or null when none."),
  modelProvider: z.string().nullable().describe("The provider of the model the agent runs, or null when unknown."),
  modelId: z.string().nullable().describe("The id of the model the agent runs, or null when unknown."),
  thinking: z.string().nullable().describe("The thinking level the agent is running with, or null when unknown."),
  task: z.string().nullable().describe("The task the agent was last given, or null when none."),
  dispatchId: z.string().nullable().describe("The id of the dispatch the agent is working on, or null when none."),
  lastText: z.string().nullable().describe("The last text the agent produced, or null when none."),
  currentFile: z.string().nullable().describe("The file the agent is working on now, or null when none."),
  filesTouched: z.string().nullable().describe("The files the agent has touched, as the harness reports them, or null when none."),
  tokensIn: z.number().nullable().describe("The input tokens the agent has used, or null when unknown."),
  tokensOut: z.number().nullable().describe("The output tokens the agent has produced, or null when unknown."),
  cacheRead: z.number().nullable().describe("The tokens the agent has read from the prompt cache, or null when unknown."),
  cacheWrite: z.number().nullable().describe("The tokens the agent has written to the prompt cache, or null when unknown."),
  cost: z.number().nullable().describe("The cost the agent has run up, or null when unknown."),
  contextTokens: z.number().nullable().describe("The number of tokens in the agent's context window now, or null when unknown."),
  contextPercent: z.number().nullable().describe("How full the agent's context window is, as a percent, or null when unknown."),
  turns: z.number().nullable().describe("The number of turns the agent has taken, or null when unknown."),
  sessionPath: z.string().nullable().describe("The path to the agent's session file, or null when none."),
  sessionId: z.string().nullable().describe("The id of the agent's harness session, or null when none."),
  project: z.string().nullable().describe("The project the agent is working in, or null when none."),
  extensionHash: z.string().nullable().describe("The hash of the orch extension the agent loaded, or null when none."),
  startedAt: z.number().nullable().describe("When the agent's run started, as a Unix time in milliseconds, or null when unknown."),
  finishedAt: z.number().nullable().describe("When the agent's run finished, as a Unix time in milliseconds, or null while it runs."),
  updatedAt: z.number().describe("When this status was last updated, as a Unix time in milliseconds."),
  blockedMessage: z.string().nullable().describe("Why the agent is blocked, or null when it is not blocked."),
}).meta({ id: "AgentStatusRow", description: "The latest status an agent reports about its run, as one row." });
export type AgentStatusRow = z.infer<typeof AGENT_STATUS_ROW>;

export const PRESENCE_ENTRY = z.strictObject({
  key: z.string().describe("The key that identifies this presence entry."),
  status: AGENT_STATUS_ROW.nullable(),
  result: z.string().nullable().describe("The result the agent last reported, or null when it has none."),
  liveness: LIVENESS_STATE,
}).meta({ id: "PresenceEntry", description: "One agent's presence on the host: its status, its last result, and whether it is alive." });
export type PresenceEntry = z.infer<typeof PRESENCE_ENTRY>;

export const AGENT_VIEW = z.strictObject({
  ...namedId("The id of the agent.", "The name of the agent."),
  label: z.string().nullable().describe("The label the agent was given, or null when none."),
  harnessId: z.string().describe("The id of the harness the agent runs under."),
  createdAt: z.number().describe("When the agent was created, as a Unix time in milliseconds."),
  kind: CALLER_KIND,
  spawnedBy: z.string().nullable().describe("The id of the agent that spawned this one, or null when no agent spawned it."),
  spawnedByName: z.string().nullable().describe("The name of the agent that spawned this one, or null when none."),
  rootAgentId: z.string().describe("The id of the root agent this agent descends from."),
  heldBy: AGENT_HOLDER.nullable().describe("Who holds the agent now, or null when it is unheld."),
  environment: AGENT_ENVIRONMENT.describe("Where the agent runs: its plexer, place, worktree, branch and host."),
  tuning: AGENT_TUNING.describe("How the agent is configured, such as its model and thinking level."),
  form: FORM_ID.nullable(),
  endedAt: z.number().nullable().describe("When the agent ended, as a Unix time in milliseconds, or null while it runs."),
}).meta({ id: "AgentView", description: "One agent, with its identity, holder, environment and tuning kept as separate facts." });
/** The four facts, side by side but never merged. */
export type AgentView = z.infer<typeof AGENT_VIEW>;

export const ENTITY = z.strictObject({
  key: z.string().describe("The key that identifies this entity."),
  paneId: z.string().nullable().describe("The id of the pane this entity sits in, or null when none."),
  managed: z.boolean().describe("Whether orch manages this entity."),
  name: z.string().nullable().describe("The name of the entity, or null when it has none."),
  tabLabel: z.string().nullable().describe("The label of the tab the entity sits in, or null when none."),
  agent: z.string().nullable().describe("The name of the agent behind this entity, or null when none."),
  focused: z.boolean().describe("Whether the entity's pane has focus."),
  backendStatus: z.string().nullable().describe("The status the backend reports for this entity, or null when unknown."),
  backend: z.string().nullable().describe("The id of the backend that runs this entity, or null when unknown."),
  presence: PRESENCE_ENTRY.nullable(),
  sessionPath: z.string().nullable().describe("The path to the entity's session file, or null when none."),
  presenceOnly: z.boolean().describe("Whether the entity is known only from presence, with no pane."),
  ended: z.boolean().describe("Whether the entity has ended."),
  space: z.string().nullable().describe("The space the entity belongs to, or null when none."),
  host: HOST_IDENTITY,
}).meta({ id: "Entity", description: "One row of the entity inventory: a pane, an agent, or a presence-only entry." });
export type Entity = z.infer<typeof ENTITY>;

export const RUN_RECORD = z.strictObject({
  dispatchId: z.string().describe("The id of the dispatch this run belongs to."),
  agentKey: z.string().describe("The key of the agent that ran the dispatch."),
  adapter: z.string().optional().describe("The id of the adapter that ran the run, when recorded."),
  model: z.string().optional().describe("The model the run used, when recorded."),
  space: z.string().optional().describe("The space the run happened in, when recorded."),
  task: z.string().optional().describe("The task the run was given, when recorded."),
  state: z.string().describe("The run's current state."),
  startedAt: z.number().describe("When the run started, as a Unix time in milliseconds."),
  finishedAt: z.number().optional().describe("When the run finished, as a Unix time in milliseconds, once it has finished."),
  tokensIn: z.number().optional().describe("The input tokens the run used, when recorded."),
  tokensOut: z.number().optional().describe("The output tokens the run produced, when recorded."),
  cacheRead: z.number().optional().describe("The tokens the run read from the prompt cache, when recorded."),
  cacheWrite: z.number().optional().describe("The tokens the run wrote to the prompt cache, when recorded."),
  cost: z.number().optional().describe("The cost of the run, when recorded."),
  turns: z.number().optional().describe("The number of turns the run took, when recorded."),
  result: JSON_VALUE.optional().describe("The result the run returned, in whatever shape its dispatch set."),
  lastError: z.string().optional().describe("The last error the run reported, when it reported one."),
}).meta({ id: "RunRecord", description: "One dispatch run: what it ran, how it went, and what it cost." });
export type RunRecord = z.infer<typeof RUN_RECORD>;

export const PANE_LABELS = z.strictObject({
  label: z.string().nullable().describe("The pane's label, or null when it has none."),
  tabLabel: z.string().nullable().describe("The pane's tab label, or null when it has none."),
}).meta({ id: "PaneLabels", description: "The label and tab label a pane shows, as the plexer reports them." });
/** Pane and tab display labels as the plexer reports them. */
export type PaneLabels = z.infer<typeof PANE_LABELS>;

export const PENDING_QUESTION_VIEW = z.strictObject({
  questionId: z.string().describe("The id of the question."),
  agentId: z.string().describe("The id of the agent that asked the question."),
  key: z.string().describe("The key of the agent that asked the question."),
  name: z.string().nullable().describe("The name of the agent that asked the question, or null when it has none."),
  host: HOST_IDENTITY,
  space: z.string().nullable().describe("The space the question was asked in, or null when none."),
  question: z.string().describe("The text of the question."),
  options: z.array(QUESTION_OPTION).describe("The answers the question offers, in the order they render."),
  askedAt: z.number().describe("When the question was asked, as a Unix time in milliseconds."),
}).meta({ id: "PendingQuestion", description: "One question an agent is waiting on a person to answer." });
/** One pending question as every client renders it. */
export type PendingQuestionView = z.infer<typeof PENDING_QUESTION_VIEW>;

export const DRIVE_STATE = z.strictObject({
  kind: z.enum(["leased", "unleased"]).describe("Whether an agent is leased to a driver or unleased."),
  owner: z.string().describe("Who drives the agent, spelled for people, in both the leased and the unleased case."),
  mine: z.boolean().describe("Whether the reader is the one driving the agent."),
}).meta({ id: "DriveState", description: "Who drives an agent right now, as readers are told it." });
/** What a reader is told about who drives an agent. `owner` is the human
 *  spelling for both cases, so no renderer has to compose the sentence. */
export type DriveState = z.infer<typeof DRIVE_STATE>;

export const PEER_STATUS = AGENT_STATUS_ROW.pick({ state: true, task: true, lastText: true, modelId: true, thinking: true, contextPercent: true, sessionPath: true, project: true }).meta({ id: "PeerStatus", description: "The status of a peer agent, as far as another agent may see it." });
export type PeerStatus = z.infer<typeof PEER_STATUS>;

export const PEER_VIEW_PEER = z.strictObject({
  key: z.string().describe("The key that identifies the peer."),
  name: z.string().describe("The name of the peer."),
  harness: z.string().describe("The id of the harness the peer runs under."),
  spawnedBy: z.string().nullable().describe("The id of the agent that spawned the peer, or null when none."),
  spawnedByName: z.string().nullable().describe("The name of the agent that spawned the peer, or null when none."),
  worktree: z.string().nullable().describe("The worktree the peer runs in, or null when none."),
  branch: z.string().nullable().describe("The git branch the peer's worktree is on, or null when none."),
  status: PEER_STATUS.nullable(),
  result: z.string().nullable().describe("The result the peer last reported, or null when it has none."),
}).meta({ id: "PeerViewPeer", description: "One peer agent as another agent may see it." });
export type PeerViewPeer = z.infer<typeof PEER_VIEW_PEER>;

export const PEER_VIEW = z.strictObject({
  peers: z.array(PEER_VIEW_PEER).optional().describe("The peers the viewer may see, when it may see any."),
  visible: z.array(z.string()).describe("The keys of the agents the viewer may see."),
  spaces: z.record(z.string(), z.string().nullable()).describe("The space of each visible agent, or null when it has none."),
  drive: z.record(z.string(), DRIVE_STATE).describe("Who drives each visible agent."),
}).meta({ id: "PeerView", description: "What one agent may see of other agents, as the peer-view call returns it." });
/** What one agent may see of another, as the `peer-view` RPC returns it. */
export type PeerView = z.infer<typeof PEER_VIEW>;

export const CLOSE_TARGET = z.strictObject({
  key: z.string().describe("The key that identifies the agent to close."),
  name: z.string().describe("The name of the agent to close."),
  backendId: z.string().nullable().describe("The id of the backend that runs the agent, or null when unknown."),
  handle: z.string().nullable().describe("The plexer handle of the agent's place, or null when none."),
  host: HOST_IDENTITY,
  recorded: PROCESS_INSTANCE.nullable(),
  placeKnown: z.boolean().describe("Whether orchd knows where the agent's place is."),
}).meta({ id: "CloseTarget", description: "One agent a close may end, as orchd answers it." });
/** One agent a close may end, as orchd answers it: the backend by id, the handle, the recorded process. */
export type CloseTargetWire = z.infer<typeof CLOSE_TARGET>;

export const REAP_CANDIDATE = z.strictObject({
  id: z.string().describe("The id of the agent."),
  name: z.string().describe("The name of the agent."),
  harnessId: z.string().describe("The id of the harness the agent runs under."),
  createdAt: z.number().describe("When the agent was created, as a Unix time in milliseconds."),
  ownership: z.discriminatedUnion("kind", [
    z.strictObject({ kind: z.literal("leased").describe("Discriminator: a holder leases the agent."), holder: z.string().describe("The holder that leases the agent.") }).meta({ id: "ReapOwnershipLeased", description: "A holder leases the agent." }),
    z.strictObject({ kind: z.literal("unleased").describe("Discriminator: no holder leases the agent."), reason: z.enum(["none", "holder-gone"]).describe("Why the agent is unleased: no holder was ever set, or its holder is gone.") }).meta({ id: "ReapOwnershipUnleased", description: "No holder leases the agent, with the reason it is unleased." }),
  ]).meta({ id: "ReapOwnership", description: "Who owns the agent: a holder that leases it, or no holder at all." }),
  processLive: z.boolean().describe("Whether the agent's process is still running."),
  classification: z.enum(["dead", "held", "idle"]).describe("How the reap sees the agent: dead, held by a holder, or idle."),
}).meta({ id: "ReapCandidate", description: "One agent that a reap could remove, with what it is and why it could go." });
export type ReapCandidate = z.infer<typeof REAP_CANDIDATE>;

export const SPACE_ROW = z.strictObject({
  ...namedId("The id of the space.", "The name of the space."),
}).meta({ id: "SpaceRow", description: "A space, by id and name." });
export type SpaceRow = z.infer<typeof SPACE_ROW>;

export const SPACE_LISTING = SPACE_ROW.extend({ home: z.string().nullable().describe("The home this plexer holds for the space, or null when it holds none.") }).meta({ id: "SpaceListing", description: "A space as the space listing shows it, with the home this plexer holds for it." });
/** A space as `orch space` lists it: with the home this plexer holds for it, if any. */
export type SpaceListing = z.infer<typeof SPACE_LISTING>;

export const ORPHAN = z.strictObject({
  ...namedId("The id of the unleased agent.", "The name of the unleased agent."),
}).meta({ id: "Orphan", description: "An unleased agent, by id and name." });

export const registerSessionResponse = z.strictObject({
  id: z.string().min(1).describe("The id of the registered session."),
  label: z.string().describe("The label the session was registered under."),
  kind: z.literal("session").describe("The kind of the registered caller, always session."),
  unleased: z.array(ORPHAN).describe("The agents that have no holder."),
  registrationWarning: z.string().optional().describe("A warning about the registration, when there is one."),
}).meta({ id: "RegisteredSession", description: "The reply to registering a session: its id, its label, and the agents that have no holder." });

export const STATUS_ROW = ENTITY.pick({ key: true, paneId: true, managed: true, name: true, agent: true, focused: true, backendStatus: true, backend: true, host: true })
  .extend(AGENT_STATUS_ROW.pick({ state: true, task: true, dispatchId: true, lastText: true }).shape)
  .extend({
    agentId: z.string().nullable().optional().describe("The id of the agent, or null when the row has none."),
    owned: z.boolean().describe("Whether the requesting caller owns the agent."),
    kind: CALLER_KIND.nullable(),
    createdAt: z.number().nullable().describe("When the agent was created, as a Unix time in milliseconds, or null when unknown."),
    pid: z.number().nullable().describe("The process id of the agent, or null when unknown."),
    tab: z.string().nullable().describe("The label of the tab the agent sits in, or null when none."),
    form: AGENT_VIEW.shape.form.describe("The form the agent takes, or null when it has none."),
    spawnedBy: z.string().nullable().describe("The id of the agent that spawned this one, or null when none."),
    worktree: z.string().nullable().describe("The worktree the agent runs in, or null when none."),
    branch: z.string().nullable().describe("The git branch the agent's worktree is on, or null when none."),
    cwd: z.string().nullable().describe("The working directory of the agent, or null when unknown."),
    model: z.string().describe("The model the agent runs, by name."),
    stateFallback: z.boolean().describe("Whether the state shown is a fallback because the agent reports none."),
    exited: z.boolean().describe("Whether the agent's process has exited."),
    alive: z.boolean().describe("Whether the agent is alive."),
    cost: z.number().describe("The cost the agent has run up."),
    ctxPercent: z.number().nullable().describe("How full the agent's context window is, as a percent, or null when unknown."),
    bridgeAttached: z.boolean().nullable().describe("Whether a bridge is attached to the agent, or null when unknown."),
    tokens: TOKEN_TOTALS.nullable(),
    spaceId: z.string().nullable().optional().describe("The id of the space the agent is in, or null when none."),
    rootAgentId: z.string().nullable().optional().describe("The id of the root agent this agent descends from, or null when unknown."),
    hostOffline: z.strictObject({ lastSeen: z.number().nullable().describe("When the host was last seen, as a Unix time in milliseconds, or null when never.") }).optional().describe("Set when the agent's host is offline, with when it was last seen."),
    askedBy: z.string().nullable().describe("The host that asked for the agent to run, or null when none."),
    endReason: z.string().nullable().describe("Why the agent ended, or null when it has not ended."),
    warning: z.string().optional().describe("A warning about the agent, when there is one."),
    lease: z.strictObject({ holderId: z.string().describe("The id of the holder that leases the agent."), holderAlive: z.boolean().describe("Whether that holder is still alive.") }).meta({ id: "StatusRowLease", description: "The lease on an agent: who holds it and whether that holder is alive." }).nullable().describe("The lease on the agent, or null when none."),
    leaseKnown: z.boolean().describe("Whether the lease on the agent is known."),
  }).meta({ id: "StatusRow", description: "One row of the fleet status, with ids for every agent and space it names." });
/** One fleet row. Ids only: every name an id stands for is in `FleetNames`, once. */
export type StatusRow = z.infer<typeof STATUS_ROW>;

export const FLEET_NAMES = z.strictObject({
  agents: z.record(z.string(), z.string()).describe("The name of each agent, keyed by agent id."),
  spaces: z.record(z.string(), z.string()).describe("The name of each space, keyed by space id."),
}).meta({ id: "FleetNames", description: "The names that every id in a fleet status stands for, once." });

export const FLEET_STATUS = z.strictObject({
  names: FLEET_NAMES,
  rows: z.array(STATUS_ROW).describe("One row per agent in the fleet."),
}).meta({ id: "FleetStatus", description: "The fleet status: every row, with the names its ids stand for." });
/** The `status` reply and the `--json` payload: rows carry ids, names travel once. */
export type FleetStatus = z.infer<typeof FLEET_STATUS>;

export const PEER_FLEET_STATUS = FLEET_STATUS.extend({ place: EVENT_LOG_PLACE }).meta({ id: "PeerFleetStatus", description: "The fleet rows an orchd answers a linked host with, and the event-log place they were read at." });
/** What an orchd answers a linked host's orchd about the agents that host asked it to run:
 *  their rows as they stand, and the place in its event log they were read at, so the asker
 *  holds that place and follows the log from exactly there. */
export type PeerFleetStatus = z.infer<typeof PEER_FLEET_STATUS>;

function capped(usedDescription: string, capDescription: string) {
  return { used: z.number().describe(usedDescription), cap: z.number().nullable().describe(capDescription) };
}

const CAPACITY_ROOT = z.strictObject({
  id: z.string().describe("The id of the pack's root agent."),
  name: z.string().describe("The name of the pack's root agent."),
}).meta({ id: "CapacityRoot", description: "The root agent a pack is built around." });

const CAPACITY_PACK = z.strictObject({
  root: CAPACITY_ROOT,
  used: z.number().describe("How many agents the pack holds."),
  cap: z.number().describe("The most agents the pack may hold."),
}).meta({ id: "CapacityPack", description: "One pack, with the agents it holds and its cap." });

const CAPACITY_SPACE = z.strictObject({
  name: z.string().describe("The name of the space."),
  ...capped("How many agents the space holds.", "The most agents the space may hold, or null when it has no cap."),
}).meta({ id: "CapacitySpace", description: "One space, with the agents it holds and its cap." });

const CAPACITY_TOTAL = z.strictObject({
  host: z.string().describe("The id of the host this total counts."),
  ...capped("How many agents the host holds in all.", "The most agents the host may hold, or null when it has no cap."),
}).meta({ id: "CapacityTotal", description: "The agents the host holds in all, against its cap." });

export const FLEET_CAPACITY = z.strictObject({
  packs: z.array(CAPACITY_PACK).readonly().describe("Each pack, with the agents it holds and its cap."),
  spaces: z.array(CAPACITY_SPACE).readonly().describe("Each space, with the agents it holds and its cap."),
  total: CAPACITY_TOTAL,
}).meta({ id: "FleetCapacity", description: "How many agents each pack and space holds, and how many the host holds in all, against their caps." });
export type FleetCapacity = z.infer<typeof FLEET_CAPACITY>;

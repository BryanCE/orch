import { QUESTION_OPTION } from "../bridge.ts";
import { CALLER_KIND, FORM_ID, LIVENESS_STATE } from "../enums.ts";
import { EVENT_LOG_PLACE } from "../event-log-place.ts";
import { PROCESS_INSTANCE } from "./caller.ts";
import { HOST_IDENTITY } from "./host.ts";
import { TOKEN_TOTALS } from "../token-totals.ts";
import { z } from "zod";

// Keys mirror ENVIRONMENT_AXES in src/store/agent-view.ts; explicit fields keep
// the required Record keys visible to Zod's inferred output type.
export const AGENT_ENVIRONMENT = z.object({
  plexer: z.string().nullable(),
  handle: z.string().nullable(),
  space: z.string().nullable(),
  worktree: z.string().nullable(),
  branch: z.string().nullable(),
  worktreeBase: z.string().nullable(),
  worktreeProvider: z.string().nullable(),
  host: HOST_IDENTITY,
  cwd: z.string(),
});
export type AgentEnvironment = z.infer<typeof AGENT_ENVIRONMENT>;

export const AGENT_HOLDER = z.object({
  orchId: z.string(),
  since: z.number(),
});
/** Who holds an agent right now, and since when. `null` is unheld — and an
 *  unheld agent is not a dead one (Rule 11: work survives its spawner). */
export type AgentHolder = z.infer<typeof AGENT_HOLDER>;

export const AGENT_TUNING = z.object({
  model: z.string().nullable(),
  thinking: z.string().nullable(),
});
/** How an agent is configured. Not environment: it survives a move. */
export type AgentTuning = z.infer<typeof AGENT_TUNING>;

export const AGENT_STATUS_ROW = z.object({
  agentId: z.string(),
  state: z.string(),
  lastError: z.string().nullable(),
  modelProvider: z.string().nullable(),
  modelId: z.string().nullable(),
  thinking: z.string().nullable(),
  task: z.string().nullable(),
  dispatchId: z.string().nullable(),
  lastText: z.string().nullable(),
  currentFile: z.string().nullable(),
  filesTouched: z.string().nullable(),
  tokensIn: z.number().nullable(),
  tokensOut: z.number().nullable(),
  cacheRead: z.number().nullable(),
  cacheWrite: z.number().nullable(),
  cost: z.number().nullable(),
  contextTokens: z.number().nullable(),
  contextPercent: z.number().nullable(),
  turns: z.number().nullable(),
  sessionPath: z.string().nullable(),
  sessionId: z.string().nullable(),
  project: z.string().nullable(),
  extensionHash: z.string().nullable(),
  startedAt: z.number().nullable(),
  finishedAt: z.number().nullable(),
  updatedAt: z.number(),
  blockedMessage: z.string().nullable(),
}).meta({ id: "AgentStatusRow" });
export type AgentStatusRow = z.infer<typeof AGENT_STATUS_ROW>;

export const PRESENCE_ENTRY = z.object({
  key: z.string(),
  status: AGENT_STATUS_ROW.nullable(),
  result: z.string().nullable(),
  liveness: LIVENESS_STATE,
}).meta({ id: "PresenceEntry" });
export type PresenceEntry = z.infer<typeof PRESENCE_ENTRY>;

export const AGENT_VIEW = z.object({
  id: z.string(),
  name: z.string(),
  label: z.string().nullable(),
  harnessId: z.string(),
  createdAt: z.number(),
  kind: CALLER_KIND,
  spawnedBy: z.string().nullable(),
  spawnedByName: z.string().nullable(),
  rootAgentId: z.string(),
  heldBy: AGENT_HOLDER.nullable(),
  environment: AGENT_ENVIRONMENT,
  tuning: AGENT_TUNING,
  form: FORM_ID.nullable(),
  endedAt: z.number().nullable(),
}).meta({ id: "AgentView" });
/** The four facts, side by side but never merged. */
export type AgentView = z.infer<typeof AGENT_VIEW>;

export const ENTITY = z.object({
  key: z.string(),
  paneId: z.string().nullable(),
  managed: z.boolean(),
  name: z.string().nullable(),
  tabLabel: z.string().nullable(),
  agent: z.string().nullable(),
  focused: z.boolean(),
  backendStatus: z.string().nullable(),
  backend: z.string().nullable(),
  presence: PRESENCE_ENTRY.nullable(),
  sessionPath: z.string().nullable(),
  presenceOnly: z.boolean(),
  ended: z.boolean(),
  space: z.string().nullable(),
  host: HOST_IDENTITY,
}).meta({ id: "Entity" });
export type Entity = z.infer<typeof ENTITY>;

export const RUN_RECORD = z.object({
  dispatchId: z.string(),
  agentKey: z.string(),
  adapter: z.string().optional(),
  model: z.string().optional(),
  space: z.string().optional(),
  task: z.string().optional(),
  state: z.string(),
  startedAt: z.number(),
  finishedAt: z.number().optional(),
  tokensIn: z.number().optional(),
  tokensOut: z.number().optional(),
  cacheRead: z.number().optional(),
  cacheWrite: z.number().optional(),
  cost: z.number().optional(),
  turns: z.number().optional(),
  result: z.unknown().optional(),
  lastError: z.string().optional(),
}).meta({ id: "RunRecord" });
export type RunRecord = z.infer<typeof RUN_RECORD>;

export const PANE_LABELS = z.object({ label: z.string().nullable(), tabLabel: z.string().nullable() }).meta({ id: "PaneLabels" });
/** Pane and tab display labels as the plexer reports them. */
export type PaneLabels = z.infer<typeof PANE_LABELS>;

export const PENDING_QUESTION_VIEW = z.object({
  questionId: z.string(),
  agentId: z.string(),
  key: z.string(),
  name: z.string().nullable(),
  host: HOST_IDENTITY,
  space: z.string().nullable(),
  question: z.string(),
  options: z.array(QUESTION_OPTION),
  askedAt: z.number(),
}).meta({ id: "PendingQuestion" });
/** One pending question as every client renders it. */
export type PendingQuestionView = z.infer<typeof PENDING_QUESTION_VIEW>;

export const DRIVE_STATE = z.object({ kind: z.enum(["leased", "unleased"]), owner: z.string(), mine: z.boolean() }).meta({ id: "DriveState" });
/** What a reader is told about who drives an agent. `owner` is the human
 *  spelling for both cases, so no renderer has to compose the sentence. */
export type DriveState = z.infer<typeof DRIVE_STATE>;

export const PEER_STATUS = AGENT_STATUS_ROW.pick({ state: true, task: true, lastText: true, modelId: true, thinking: true, contextPercent: true, sessionPath: true, project: true }).meta({ id: "PeerStatus" });
export type PeerStatus = z.infer<typeof PEER_STATUS>;

export const PEER_VIEW_PEER = z.object({
  key: z.string(),
  name: z.string(),
  harness: z.string(),
  spawnedBy: z.string().nullable(),
  spawnedByName: z.string().nullable(),
  worktree: z.string().nullable(),
  branch: z.string().nullable(),
  status: PEER_STATUS.nullable(),
  result: z.string().nullable(),
}).meta({ id: "PeerViewPeer" });
export type PeerViewPeer = z.infer<typeof PEER_VIEW_PEER>;

export const PEER_VIEW = z.object({
  peers: z.array(PEER_VIEW_PEER).optional(),
  visible: z.array(z.string()),
  spaces: z.record(z.string(), z.string().nullable()),
  drive: z.record(z.string(), DRIVE_STATE),
}).meta({ id: "PeerView" });
/** What one agent may see of another, as the `peer-view` RPC returns it. */
export type PeerView = z.infer<typeof PEER_VIEW>;

export const CLOSE_TARGET = z.object({
  key: z.string(),
  name: z.string(),
  backendId: z.string().nullable(),
  handle: z.string().nullable(),
  host: HOST_IDENTITY,
  recorded: PROCESS_INSTANCE.nullable(),
  placeKnown: z.boolean(),
}).meta({ id: "CloseTarget" });
/** One agent a close may end, as orchd answers it: the backend by id, the handle, the recorded process. */
export type CloseTargetWire = z.infer<typeof CLOSE_TARGET>;

export const REAP_CANDIDATE = z.object({
  id: z.string(),
  name: z.string(),
  harnessId: z.string(),
  createdAt: z.number(),
  ownership: z.discriminatedUnion("kind", [
    z.object({ kind: z.literal("leased"), holder: z.string() }),
    z.object({ kind: z.literal("unleased"), reason: z.enum(["none", "holder-gone"]) }),
  ]),
  processLive: z.boolean(),
  classification: z.enum(["dead", "held", "idle"]),
}).meta({ id: "ReapCandidate" });
export type ReapCandidate = z.infer<typeof REAP_CANDIDATE>;

export const SPACE_ROW = z.object({ id: z.string(), name: z.string() }).meta({ id: "SpaceRow" });
export type SpaceRow = z.infer<typeof SPACE_ROW>;

export const SPACE_LISTING = SPACE_ROW.extend({ home: z.string().nullable() }).meta({ id: "SpaceListing" });
/** A space as `orch space` lists it: with the home this plexer holds for it, if any. */
export type SpaceListing = z.infer<typeof SPACE_LISTING>;

export const ORPHAN = z.object({ id: z.string(), name: z.string() }).meta({ id: "Orphan" });

export const registerSessionResponse = z.object({
  id: z.string().min(1),
  label: z.string(),
  kind: z.literal("session"),
  unleased: z.array(ORPHAN),
  registrationWarning: z.string().optional(),
}).meta({ id: "RegisteredSession" });

export const STATUS_ROW = ENTITY.pick({ key: true, paneId: true, managed: true, name: true, agent: true, focused: true, backendStatus: true, backend: true, host: true })
  .extend(AGENT_STATUS_ROW.pick({ state: true, task: true, dispatchId: true, lastText: true }).shape)
  .extend({
    agentId: z.string().nullable().optional(),
    owned: z.boolean(),
    kind: CALLER_KIND.nullable(),
    createdAt: z.number().nullable(),
    pid: z.number().nullable(),
    tab: z.string().nullable(),
    form: AGENT_VIEW.shape.form,
    spawnedBy: z.string().nullable(),
    worktree: z.string().nullable(),
    branch: z.string().nullable(),
    cwd: z.string().nullable(),
    model: z.string(),
    stateFallback: z.boolean(),
    exited: z.boolean(),
    alive: z.boolean(),
    cost: z.number(),
    ctxPercent: z.number().nullable(),
    bridgeAttached: z.boolean().nullable(),
    tokens: TOKEN_TOTALS.nullable(),
    spaceId: z.string().nullable().optional(),
    rootAgentId: z.string().nullable().optional(),
    hostOffline: z.object({ lastSeen: z.number().nullable() }).optional(),
    askedBy: z.string().nullable(),
    endReason: z.string().nullable(),
    warning: z.string().optional(),
    lease: z.object({ holderId: z.string(), holderAlive: z.boolean() }).nullable(),
    leaseKnown: z.boolean(),
  }).meta({ id: "StatusRow" });
/** One fleet row. Ids only: every name an id stands for is in `FleetNames`, once. */
export type StatusRow = z.infer<typeof STATUS_ROW>;

const FLEET_NAMES = z.object({ agents: z.record(z.string(), z.string()), spaces: z.record(z.string(), z.string()) }).meta({ id: "FleetNames" });

export const FLEET_STATUS = z.object({
  names: FLEET_NAMES,
  rows: z.array(STATUS_ROW),
}).meta({ id: "FleetStatus" });
/** The `status` reply and the `--json` payload: rows carry ids, names travel once. */
export type FleetStatus = z.infer<typeof FLEET_STATUS>;

export const PEER_FLEET_STATUS = FLEET_STATUS.extend({ place: EVENT_LOG_PLACE }).meta({ id: "PeerFleetStatus" });
/** What an orchd answers a linked host's orchd about the agents that host asked it to run:
 *  their rows as they stand, and the place in its event log they were read at, so the asker
 *  holds that place and follows the log from exactly there. */
export type PeerFleetStatus = z.infer<typeof PEER_FLEET_STATUS>;

export const FLEET_CAPACITY = z.object({
  packs: z.array(z.object({ root: z.object({ id: z.string(), name: z.string() }), used: z.number(), cap: z.number() })).readonly(),
  spaces: z.array(z.object({ name: z.string(), used: z.number(), cap: z.number().nullable() })).readonly(),
  total: z.object({ host: z.string(), used: z.number(), cap: z.number().nullable() }),
}).meta({ id: "FleetCapacity" });
export type FleetCapacity = z.infer<typeof FLEET_CAPACITY>;

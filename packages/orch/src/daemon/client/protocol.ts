import { z } from "zod";
import { WORKTREE_LANDINGS, WORKTREE_PROVIDER_IDS } from "../../types/worktree.ts";
import type { HostedProcess } from "../../types/process.ts";
import { HostSchema } from "../../settings/schema.ts";
import { AGENT_STATES } from "../../agent-state.ts";
import { AGENT_STATUS_ROW, AGENT_VIEW, CALLER_KIND, ENTITY, FORM_ID, HOST_ID, HOST_IDENTITY, HOST_OS, LIVENESS_STATE, PRESENCE_ENTRY, RUN_RECORD } from "./fleet-schemas.ts";
import { THINKING_LEVELS } from "../../types/policy.ts";
import { LOG_LEVELS, type CallerCredential, type CallerSession, type LogRecord, type TokenTotals, type WorkerCallerContext, type WorkerRequest } from "../../types/core.ts";
import { HOST_LINK_STATES, SIGNAL_OUTCOMES, type HostGreeting, type HostLinkView } from "../../types/host.ts";
import type { FleetCapacity } from "../../policy/capacity.ts";
import type { AgentNotice } from "../../shared/bridge-message.ts";
import type { PaneLabels } from "../../types/plexer.ts";
import { CHECK_STATUSES, type CheckFinding } from "../../types/doctor.ts";
import type { NotifierChoice } from "../../types/notify.ts";
import { ORCH_RUNTIMES } from "../../runtimes.ts";
import { ADAPTER_IDS, type HarnessModel, type SessionView, type SessionViewEntry } from "../../types/adapter.ts";
import { COUNCIL_NAME } from "../../council/layout.ts";
import { RESULT_SOURCES, type AgentRead, type AgentReading } from "../../types/agent-read.ts";
import type { FleetStatus, PeerFleetStatus, PeerStatus, PeerView, PeerViewPeer, PendingQuestionView } from "../../types/daemon.ts";
import { QUESTION_OPTION_KINDS, type QuestionOption } from "../../types/question.ts";
import type { BridgeNotification, DriveState } from "../../types/agent.ts";
import type { ResultReport, StatusPatch } from "../../types/presence.ts";
import { GRANT_KINDS, KEY_ALGORITHMS, SIGNER_KINDS, type EnrolledKey, type GrantRequest, type SpaceListing, type SpaceRow, type SpawnRegistration } from "../../types/store.ts";
import { BACKEND_IDS, type BackendGroup } from "../../types/backend.ts";
import type { CloseTargetWire } from "../../entities/close-targets.ts";
import type { ReapCandidate, StatusRow } from "../../types/command.ts";
import { isLane, TASK_STATES, type Lane, type PackIntakeRec, type TaskAttemptRec, type TaskOptions, type TaskRec } from "../../types/queue.ts";

/** Enums more than one shape carries, so the JSON export names each once. */
const ADAPTER_ID = z.enum(ADAPTER_IDS);
const AGENT_STATE = z.enum(AGENT_STATES);
const BACKEND_ID = z.enum(BACKEND_IDS);
const WORKTREE_PROVIDER = z.enum(WORKTREE_PROVIDER_IDS);
const SIGNER_KIND = z.enum(SIGNER_KINDS);
const SIGNAL_OUTCOME = z.enum(SIGNAL_OUTCOMES);
const LOG_LEVEL = z.enum(LOG_LEVELS);

/** How hard an agent thinks. */
const THINKING = z.enum(THINKING_LEVELS);

/** One line of orch's log, as a log read returns it. */
const LOG_RECORD = z.object({
  proc: z.enum(["orchd", "cli"]),
  pid: z.number().int(),
  at: z.number(),
  level: LOG_LEVEL,
  event: z.string().min(1),
  correlationId: z.string().optional(),
  agentId: z.string().optional(),
  fields: z.record(z.string(), z.union([z.string(), z.number(), z.boolean(), z.null()])).optional(),
}) satisfies z.ZodType<LogRecord>;

/** A queue lane's name. A brand, so its JSON shape is stated for the export. */
const LANE = z.custom<Lane>(isLane).meta({ id: "Lane", type: "string", minLength: 1 });

/** A task's options: the named ones checked, any other key kept as sent. */
const TASK_OPTIONS = z.looseObject({
  agent: z.string().optional(),
  harness: z.string().optional(),
  model: z.string().optional(),
  lane: LANE.optional(),
  constraints: z.record(z.string(), z.unknown()).optional(),
}) satisfies z.ZodType<TaskOptions>;

const TASK_ATTEMPT_REC = z.object({
  since: z.number(),
  until: z.number().nullable(),
  agentId: z.string(),
  dispatchId: z.string(),
  outcome: z.enum(["done", "failed"]).nullable(),
  result: z.unknown(),
  error: z.string().nullable(),
}) satisfies z.ZodType<TaskAttemptRec>;

const TASK_REC = z.object({
  id: z.string(),
  text: z.string(),
  opts: TASK_OPTIONS,
  enqueuedBy: z.string(),
  scopeAgentId: z.string().nullable(),
  scopePackId: z.string().nullable(),
  scopeSpaceId: z.string().nullable(),
  createdAt: z.string(),
  updatedAt: z.string(),
  state: z.enum(TASK_STATES),
  stale: z.boolean(),
  attempts: z.array(TASK_ATTEMPT_REC),
  error: z.string().optional(),
}) satisfies z.ZodType<TaskRec>;

const PACK_INTAKE_REC = z.object({ packId: z.string(), spaceId: z.string(), since: z.number(), until: z.number().nullable() }) satisfies z.ZodType<PackIntakeRec>;

const PANE_LABELS = z.object({ label: z.string().nullable(), tabLabel: z.string().nullable() }) satisfies z.ZodType<PaneLabels>;

const QUESTION_OPTION = z.object({ id: z.string(), label: z.string(), kind: z.enum(QUESTION_OPTION_KINDS) }) satisfies z.ZodType<QuestionOption>;

/** A question an agent asks, as its bridge publishes it. */
const AGENT_NOTICE = z.object({
  notice: z.literal("question"),
  agentId: z.string(),
  questionId: z.string(),
  question: z.string(),
  askedAt: z.number(),
  options: z.array(QUESTION_OPTION).readonly(),
}) satisfies z.ZodType<AgentNotice>;

const PENDING_QUESTION_VIEW = z.object({
  questionId: z.string(),
  agentId: z.string(),
  key: z.string(),
  name: z.string().nullable(),
  host: HOST_IDENTITY,
  space: z.string().nullable(),
  question: z.string(),
  options: z.array(QUESTION_OPTION),
  askedAt: z.number(),
}) satisfies z.ZodType<PendingQuestionView>;

const DRIVE_STATE = z.object({ kind: z.enum(["leased", "unleased"]), owner: z.string(), mine: z.boolean() }) satisfies z.ZodType<DriveState>;

const PEER_STATUS = AGENT_STATUS_ROW.pick({ state: true, task: true, lastText: true, modelId: true, thinking: true, contextPercent: true, sessionPath: true, project: true }) satisfies z.ZodType<PeerStatus>;

const PEER_VIEW_PEER = z.object({
  key: z.string(),
  name: z.string(),
  harness: z.string(),
  spawnedBy: z.string().nullable(),
  spawnedByName: z.string().nullable(),
  worktree: z.string().nullable(),
  branch: z.string().nullable(),
  status: PEER_STATUS.nullable(),
  result: z.string().nullable(),
}) satisfies z.ZodType<PeerViewPeer>;

const PEER_VIEW = z.object({
  peers: z.array(PEER_VIEW_PEER).optional(),
  visible: z.array(z.string()),
  spaces: z.record(z.string(), z.string().nullable()),
  drive: z.record(z.string(), DRIVE_STATE),
}) satisfies z.ZodType<PeerView>;

const agentWorktreeSchema = z.object({ path: z.string(), branch: z.string(), base: z.string(), provider: WORKTREE_PROVIDER });

export const RPC_ERROR_CODES = [
  "INVALID_REQUEST", "INVALID_PARAMS", "METHOD_NOT_FOUND", "HANDLER_ERROR",
  "UNKNOWN_AGENT", "IDENTITY_REQUIRED", "IDENTITY_UNAVAILABLE", "RPC_ERROR", "MONITOR_ARMED",
] as const;

/** What a launched agent is: a lead has the tools that drive and watch other agents, a worker does not. */
export const AGENT_ROLES = ["lead", "worker"] as const;

/** The verbs that hold a stream open; `close --stream` kills any of them. */
export const STREAM_VERBS = ["events", "monitor"] as const;
export type StreamVerb = (typeof STREAM_VERBS)[number];
export type RpcErrorCode = (typeof RPC_ERROR_CODES)[number];

export function isRpcErrorCode(value: unknown): value is RpcErrorCode {
  return typeof value === "string" && RPC_ERROR_CODES.some((code) => code === value);
}

const CALLER_SESSION = z.object({ harnessId: z.string(), sessionId: z.string().nullable(), pid: z.number().int().nullable() }) satisfies z.ZodType<CallerSession>;
/** What a caller says about itself with no store; orchd resolves it to an agent. */

/** A pid and its start token, meaningless without the host it runs on. */
export const PROCESS_INSTANCE = z.object({ pid: z.number().int().positive(), startToken: z.string().nullable() });

/** One process instance on one host. */
export const HOSTED_PROCESS = PROCESS_INSTANCE.extend({ host: HOST_ID }) satisfies z.ZodType<HostedProcess>;

const CALLER = z.object({
  launch: z.string().nullable(),
  session: CALLER_SESSION.nullable(),
  pid: z.number().int().positive(),
}) satisfies z.ZodType<CallerCredential>;


export const HOST_GREETING = z.object({ host: HOST_IDENTITY, commit: z.string().nullable(), version: z.string() }).strict() satisfies z.ZodType<HostGreeting>;

const HOST_LINK_VIEW = z.object({
  name: z.string(),
  dest: z.string(),
  state: z.enum(HOST_LINK_STATES),
  hostId: HOST_ID.nullable(),
  greeting: HOST_GREETING.nullable(),
  reason: z.string().nullable(),
  lastSeen: z.number().nullable(),
  retryAt: z.number().nullable(),
  attempt: z.number().int().nullable(),
}) satisfies z.ZodType<HostLinkView>;

/** What orchd stored when it registered the caller's row: the process it keys
 *  liveness and token-less identity on, and the session token it matches. */
const STORED_IDENTITY = z.object({
  process: z.object({
    pid: z.number().int(),
    startToken: z.string().nullable(),
    since: z.number(),
    host: HOST_IDENTITY.nullable(),
    liveness: LIVENESS_STATE,
  }).nullable(),
  sessionToken: z.string().nullable(),
  claimedAt: z.number().nullable(),
});

/** Fields on every governed write. `callDaemon` sends `caller`; orchd stamps the actor fields from it before the handler runs (`stampGovernance`); `governWrite` reads them. */
const GOVERNANCE = z.object({
  caller: CALLER.optional(),
  actor: z.string().min(1).optional(),
  actorSpace: z.string().optional(),
  actorIsOperator: z.boolean().optional(),
  steal: z.boolean().optional(),
  crossSpace: z.boolean().optional(),
});
export type Governance = z.infer<typeof GOVERNANCE>;


/** What a worker header says about one agent's place and its spawner's reach. */
const WORKER_HEADER_CONTEXT = z.object({
  maySpawn: z.boolean(),
  cwd: z.string().optional(),
  worktreeBranch: z.string().optional(),
  spawnerRepliable: z.boolean().optional(),
}) satisfies z.ZodType<WorkerCallerContext>;

/** Work wrapped in the worker header for that harness and context. orchd adds the rules of
 *  the agent's project where the agent runs. */
const WORKER_REQUEST = z.object({ harness: ADAPTER_ID.nullable(), context: WORKER_HEADER_CONTEXT }) satisfies z.ZodType<WorkerRequest>;

const nonBlank = z.string().refine((value) => value.trim().length > 0, "must not be blank");
const PROMPT_CHANGE = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("list") }),
  z.object({ kind: z.literal("add"), entry: nonBlank }),
  z.object({ kind: z.literal("remove"), position: z.number().int().positive() }),
  z.object({ kind: z.literal("clear") }),
  z.object({ kind: z.literal("set"), value: nonBlank, base: z.string().min(1).nullable() }),
]);
export type PromptChange = z.infer<typeof PROMPT_CHANGE>;
/** The human's decision on a request a linked host holds for this host's work: approve for `ttlMs`, or deny. */
const ORIGIN_DECISION = z.discriminatedUnion("decision", [
  z.object({ decision: z.literal("approve"), ttlMs: z.number().int().positive() }),
  z.object({ decision: z.literal("deny") }),
]);
const optionalText = z.string().transform((value) => value.length === 0 ? undefined : value).optional();
/** The harness and tuning a restart relaunches an agent on. */
const RELAUNCH = z.object({
  harnessId: nonBlank,
  extension: nonBlank,
  model: nonBlank,
  thinking: THINKING,
});

const notifyParams = z.object({
  key: nonBlank,
  agent: z.string().nullable(),
  tab: z.string().nullable(),
  model: z.string().nullable(),
  oldState: AGENT_STATE,
  newState: AGENT_STATE,
  ts: nonBlank,
  space: optionalText,
  task: optionalText,
  lastError: optionalText,
  cost: z.number().optional(),
}) satisfies z.ZodType<BridgeNotification>;

const STATUS_PATCH = z.object({
  state: AGENT_STATE.optional(),
  lastError: z.string().nullish(),
  model: z.object({ provider: z.string(), id: z.string() }).nullish(),
  thinking: z.string().nullish(),
  task: z.string().nullish(),
  dispatchId: z.string().nullish(),
  lastText: z.string().nullish(),
  currentFile: z.string().nullish(),
  filesTouched: z.array(z.string()).nullish(),
  tokens: z.object({ input: z.number(), output: z.number(), cacheRead: z.number(), cacheWrite: z.number() }).nullish(),
  cost: z.number().nullish(),
  context: z.object({ tokens: z.number(), percent: z.number().nullish() }).nullish(),
  turns: z.number().nullish(),
  sessionPath: z.string().nullish(),
  sessionId: z.string().nullish(),
  project: z.string().nullish(),
  extensionHash: z.string().nullish(),
  startedAt: z.number().nullish(),
  finishedAt: z.number().nullish(),
  blockedMessage: z.string().nullish(),
}) satisfies z.ZodType<StatusPatch>;

const RESULT_REPORT = z.object({
  text: z.string(),
  dispatchId: z.string().nullish(),
  task: z.string().nullish(),
  model: z.object({ provider: z.string(), id: z.string() }).nullish(),
  thinking: z.string().nullish(),
  tokens: z.object({ input: z.number(), output: z.number(), cacheRead: z.number(), cacheWrite: z.number() }).nullish(),
  cost: z.number().nullish(),
  turns: z.number().nullish(),
  sessionPath: z.string().nullish(),
  finishedAt: z.number(),
}) satisfies z.ZodType<ResultReport>;

const SESSION_CLAIM = z.object({
  token: z.string(),
  pid: z.number().int().positive(),
  sessionToken: z.string().nullish(),
  harness: z.string(),
  cwd: z.string(),
  label: z.string().optional(),
  space: z.string().nullish(),
  /** The plexer env vars set in the caller's environment, raw. orchd runs plexer
   *  detection over them; the caller never probes a plexer itself. */
  plexerEnv: z.record(z.string(), z.string()),
});
export type SessionClaim = z.infer<typeof SESSION_CLAIM>;

/** The one record a placed spawn states, over the wire: the same shape as
 *  {@link SpawnRegistration}, checked field by field at the daemon. */
const SPAWN_REGISTRATION = z.object({
  form: AGENT_VIEW.shape.form.unwrap(),
  key: nonBlank,
  harnessId: nonBlank,
  backendId: nonBlank.optional(),
  placed: z.boolean(),
  handle: z.string().optional(),
  cwd: z.string(),
  project: z.string().nullable(),
  name: nonBlank,
  space: z.string().optional(),
  model: z.string(),
  thinking: THINKING.optional(),
  spawner: z.string().nullable(),
  owner: z.string().optional(),
  worktree: agentWorktreeSchema.optional(),
  process: HOSTED_PROCESS,
}) satisfies z.ZodType<SpawnRegistration>;

const LEASE_RESULT = z.object({ id: z.string(), name: z.string() });

/** One agent a spawn launches. `readOnly` is set for a read-only agent, with the one directory it may write in, absolute, or null for none. */
const SPAWN_AGENT = z.object({ name: nonBlank, harness: ADAPTER_ID, model: nonBlank, thinking: THINKING, prompt: z.string().nullable(), readOnly: z.object({ out: nonBlank.nullable() }).nullable() });
/** The worktree a launch asked for: the provider that makes it. orchd adds its own worktree settings. */
const SPAWN_WORKTREE = z.object({ provider: WORKTREE_PROVIDER }).nullable();
/** One agent a spawn or tile started: where it landed and the tuning it launched on. */
const SPAWNED_AGENT = z.object({
  key: z.string(),
  handle: z.string(),
  name: z.string(),
  cwd: z.string(),
  branch: z.string().nullable(),
  harness: ADAPTER_ID,
  model: z.string(),
  thinking: THINKING,
});
/** What the CLI needs to know of a harness after a launch: what says an agent of it came up (its
 *  link attaching, or the status its hooks report on start; null when it gives no signal), and
 *  whether its running sessions take a model pin. */
const HARNESS_TRAITS = z.object({ id: ADAPTER_ID, startup: z.enum(["bridge", "start"]).nullable(), takesModel: z.boolean() });
export type HarnessTraits = z.infer<typeof HARNESS_TRAITS>;
/** A tab of the caller's plexer, as the plexer lists it. */
const BACKEND_GROUP = z.object({
  id: z.string(),
  label: z.string().nullable(),
  workspace: z.string().nullable(),
  focused: z.boolean(),
  number: z.number().nullable(),
  placementCount: z.number().nullable(),
  status: z.string().nullable(),
}) satisfies z.ZodType<BackendGroup>;
/** What `orch tab` does to a tab of the caller's plexer. `new` opens one in the named space's
 *  home, else beside the caller. */
const TAB_ACTION = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("list"), all: z.boolean() }),
  z.object({ kind: z.literal("new"), label: z.string().nullable(), cwd: nonBlank, space: nonBlank.nullable() }),
  z.object({ kind: z.literal("rename"), target: nonBlank, label: nonBlank }),
  z.object({ kind: z.literal("close"), target: nonBlank }),
  z.object({ kind: z.literal("focus"), target: nonBlank }),
]);
export type TabAction = z.infer<typeof TAB_ACTION>;
/** Why a launch does not apply in the caller's environment. */
/** What sending one text to a council's members came to: who took it, and who did not and why. */
const COUNCIL_SENT = {
  deliveries: z.array(z.object({ member: z.string(), key: z.string(), id: z.string(), ack: z.enum(["acknowledged", "unavailable"]) })),
  refused: z.array(z.object({ member: z.string(), reason: z.string() })),
};

const ENVIRONMENT_ANSWER = z.object({ outcome: z.literal("answer"), reason: z.literal("no-environment-role"), text: z.string() });

/** A fleet a spawn launched. `headless`: placed nowhere, so each agent's key is its handle.
 *  `notes` are the lines the launch reports in order. `panes` are this machine's panes showing
 *  agents on `host`. */
const SPAWNED = z.object({
  outcome: z.literal("spawned"),
  backend: z.string(),
  headless: z.boolean(),
  host: z.string().nullable(),
  tab: z.string().nullable(),
  requested: z.number().int().positive(),
  agents: z.array(SPAWNED_AGENT),
  panes: z.array(z.object({ key: z.string(), handle: z.string() })),
  harnesses: z.array(HARNESS_TRAITS),
  notes: z.array(z.string()),
});

/** A council, by the name it was convened under and the directory it was convened from. */
const COUNCIL = { name: z.string().regex(COUNCIL_NAME, "a council's name is letters, digits, - and _"), cwd: nonBlank };
/** One member's review of one round, with what its run cost. A review still running has no score and no problem. */
const COUNCIL_REVIEW = z.object({
  round: z.number().int().positive(),
  member: z.string(),
  score: z.number().int().nullable(),
  problem: z.string().nullable(),
  scoredAt: z.number().nullable(),
  model: z.string().nullable(),
  cost: z.number().nullable(),
});

/** When a council stops, as the `council.stop` setting gives it. */
const COUNCIL_STOP = z.discriminatedUnion("stop", [
  z.object({ stop: z.literal("rounds"), rounds: z.number().int().positive() }),
  z.object({ stop: z.literal("score"), targetScore: z.number().positive(), patience: z.number().int().nonnegative() }),
]);

/** What a rename did to the pane showing the agent, apart from the name orch records: the
 *  border relabelled, no border to relabel, or a relabel that failed and why. */
const CHROME_OUTCOME = z.object({ chrome: z.enum(["renamed", "none", "failed"]), chromeError: z.string().nullable() });
export type ChromeOutcome = z.infer<typeof CHROME_OUTCOME>;

/** Where a resolved agent runs. `here`: this machine, with the plexer and handle its pane is
 *  addressed by. `host`: a linked host, named; only that host's orchd acts on it. */
const LIFECYCLE_PLACE = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("here"), plexer: z.string().nullable(), handle: z.string() }),
  z.object({ kind: z.literal("host"), host: z.string() }),
]);
export type LifecyclePlace = z.infer<typeof LIFECYCLE_PLACE>;

/** A viewer's terminal, in character cells. */
/** One key a host presents: its known_hosts line, and the fingerprint a person compares. */
const HOST_KEY = z.object({ line: z.string().min(1), fingerprint: z.string() });
const SCREEN_SIZE = z.object({ cols: z.number().int().positive(), rows: z.number().int().positive() });

const CLOSE_TARGET = z.object({
  key: z.string(),
  name: z.string(),
  backendId: z.string().nullable(),
  handle: z.string().nullable(),
  host: HOST_IDENTITY,
  recorded: PROCESS_INSTANCE.nullable(),
  placeKnown: z.boolean(),
}) satisfies z.ZodType<CloseTargetWire>;

const REAP_CANDIDATE = z.object({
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
}) satisfies z.ZodType<ReapCandidate>;

const SPACE_ROW = z.object({ id: z.string(), name: z.string() }) satisfies z.ZodType<SpaceRow>;
const SPACE_LISTING = SPACE_ROW.extend({ home: z.string().nullable() }) satisfies z.ZodType<SpaceListing>;
const GRANT_REQUEST = z.object({ id: z.string(), kind: z.enum(GRANT_KINDS), params: z.record(z.string(), z.string()), requestedBy: z.string().nullable(), requestedAt: z.number() }) satisfies z.ZodType<GrantRequest>;
export const ENROLLED_KEY = z.object({ signer: z.string(), algorithm: z.enum(KEY_ALGORITHMS), public_key: z.string(), always_verified: z.boolean() }) satisfies z.ZodType<EnrolledKey>;
const SIGNER_VIEW = z.object({ kind: SIGNER_KIND, keyName: z.string() });
/** How grants are approved, as a client sees it: orch's own grants, or garm's signer and its key's name. */
const SIGNING_VIEW = z.union([z.object({ kind: z.literal("orch") }), SIGNER_VIEW]);
export type SigningView = z.infer<typeof SIGNING_VIEW>;
const TASK = z.object({ task: TASK_REC });

const OK = z.object({ ok: z.literal(true) });
const HARNESS_MODEL = z.object({ spec: z.string(), label: z.string().optional(), resolved: z.string().optional() }) satisfies z.ZodType<HarnessModel>;
const ACCEPTED = z.object({
  accepted: z.literal(true),
  id: z.string(),
  ack: z.enum(["acknowledged", "unavailable"]),
});
const SUBSYSTEM = z.enum(["running", "stopped"]);
const CHECK_FINDING = z.object({
  id: z.string(),
  label: z.string(),
  status: z.enum(CHECK_STATUSES),
  detail: z.string(),
  fix: z.object({ description: z.string(), destructive: z.boolean().optional() }).optional(),
  backends: z.array(z.object({
    id: z.string(),
    detected: z.boolean().optional(),
    enabled: z.boolean().optional(),
    active: z.boolean().optional(),
    insideSession: z.boolean(),
    roles: z.array(z.string()).readonly(),
    space: z.string().nullable(),
  })).optional(),
  ignoredRecords: z.array(z.object({ path: z.string(), reason: z.string() })).optional(),
}) satisfies z.ZodType<CheckFinding>;
const NOTIFIER_CHOICE = z.object({
  id: z.string(),
  label: z.string(),
  available: z.boolean(),
  remediation: z.string(),
  requiredFields: z.array(z.object({ name: z.string(), label: z.string(), description: z.string().optional(), secret: z.boolean().optional() })).readonly(),
}) satisfies z.ZodType<NotifierChoice>;

const ORPHAN = z.object({ id: z.string(), name: z.string() });

/** One other leading orch the caller may talk to. `project` is the repository its cwd sits in, else the cwd. */
const PEER_ORCH = z.object({ id: z.string(), name: z.string(), label: z.string().nullable(), harness: z.string(), space: z.string().nullable(), host: z.string(), cwd: z.string(), project: z.string() });
export type PeerOrch = z.infer<typeof PEER_ORCH>;

/** What an abort did: the turn cancelled, or why abort does not apply to that agent. */
const ABORTED = z.discriminatedUnion("outcome", [
  z.object({ outcome: z.literal("aborted") }),
  z.object({ outcome: z.literal("answer"), reason: z.enum(["no-pane", "no-environment-role"]), text: z.string() }),
]);

/** Why a pane verb does not apply to an agent. */
const PANE_ANSWER = z.object({ kind: z.literal("answer"), reason: z.enum(["no-pane", "no-environment-role"]), text: z.string() });

/** What a pane verb does to the pane an agent sits in, where the agent runs. `move` to a null
 *  tab opens a new one; a null split lets the tiling planner pick. `group` only reads which
 *  group the pane is in. */
const PANE_ACTION = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("keys"), keys: z.array(nonBlank).min(1) }),
  z.object({ kind: z.literal("focus") }),
  z.object({ kind: z.literal("zoom"), mode: z.enum(["on", "off", "toggle"]) }),
  z.object({ kind: z.literal("label"), label: nonBlank }),
  z.object({ kind: z.literal("move"), tab: nonBlank.nullable(), split: z.enum(["down", "right"]).nullable(), label: z.string().nullable() }),
  z.object({ kind: z.literal("group") }),
]);
export type PaneAction = z.infer<typeof PANE_ACTION>;

/** A pane verb done: the pane's handle and the group it is in after it, or why it did not apply. */
const PANE_OUTCOME = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("done"), handle: z.string(), group: z.string().nullable() }),
  PANE_ANSWER,
]);
export type PaneOutcome = z.infer<typeof PANE_OUTCOME>;

/** A harness relaunch in place: `reload` has the harness reload itself; `restart` quits it and
 *  launches it again, on another harness or model when one is named. The orchd where the
 *  agent runs plans the launch with its own settings. */
const LIFECYCLE_REQUEST = z.discriminatedUnion("verb", [
  z.object({ verb: z.literal("reload") }),
  z.object({ verb: z.literal("restart"), harness: nonBlank.nullable(), model: nonBlank.nullable(), thinking: nonBlank.nullable(), form: FORM_ID.nullable() }),
]);
export type LifecycleRequest = z.infer<typeof LIFECYCLE_REQUEST>;

/** How a reload or restart went: why not when it failed; the command a restart launched, and the
 *  harness and tuning the agent's store moved it onto, once it got that far; `bridge` when a
 *  bridge came back and reported; `form` the form the agent runs in now. */
const LIFECYCLE_OUTCOME = z.object({ ok: z.boolean(), reason: z.string().nullable(), command: z.string().nullable(), relaunched: RELAUNCH.nullable(), bridge: z.boolean(), form: FORM_ID.nullable() });
export type LifecycleOutcome = z.infer<typeof LIFECYCLE_OUTCOME>;

/** Whether an agent reached the state a wait asked for in time, and the state it was last in. */
const WAITED = z.object({ reached: z.boolean(), state: AGENT_STATE.nullable() });
/** What review reads off an agent's branch: how far it is ahead of its base, its last subject, and the diff. */
const WORKTREE_REVIEW = z.object({ summary: z.string(), diff: z.string(), commitsAhead: z.number().int().nonnegative() });
/** One finished agent's branch waiting for review. `key` is the address the agent answers to;
 *  `host` names the linked host its worktree is on, null when it is on this one. */
const REVIEW_ITEM = z.object({
  target: z.string(),
  key: z.string(),
  branch: z.string(),
  worktree: z.string(),
  base: z.string(),
  state: z.literal("done"),
  task: z.string(),
  summary: z.string(),
  diff: z.string(),
  commitsAhead: z.number().int().nonnegative(),
  adapter: z.string(),
  provider: WORKTREE_PROVIDER,
  /** The agent has ended: its work stands, and there is nobody left to send feedback to. */
  ended: z.boolean(),
  host: z.string().nullable(),
});
/** What orchd did with an agent's worktree, on the host the worktree is on. */
const WORKTREE_ACTED = z.discriminatedUnion("action", [
  z.object({ action: z.literal("review"), review: WORKTREE_REVIEW }),
  z.object({ action: z.literal("land"), strategy: z.enum(WORKTREE_LANDINGS) }),
  z.object({ action: z.literal("remove") }),
]);
export type WorktreeActed = z.infer<typeof WORKTREE_ACTED>;
export type WorktreeAction = WorktreeActed["action"];

/** One orphan worktree `orch clean --worktrees` looked at, and what it did with it. `reason` says
 *  what work a kept or discarded one held, or why it failed; null when it was removed clean. */
const WORKTREE_CLEANED = z.object({
  path: z.string(),
  branch: z.string().nullable(),
  outcome: z.enum(["removed", "kept", "discarded", "failed"]),
  reason: z.string().nullable(),
});
/** The orphan worktrees of one repository: how many orch made there, and each one cleaned. A
 *  directory outside a repository is refused with why. */
const WORKTREES_CLEANED = z.union([
  z.object({ refused: z.string() }),
  z.object({ found: z.number().int().nonnegative(), cleaned: z.array(WORKTREE_CLEANED) }),
]);

/** A drive or kill verb a linked host's orchd asks this one to do on an agent it asked this
 *  host to run. The asking orchd already ruled on it (lease gate, close authority); `actor` is
 *  the agent it resolved the caller to, or null for one with no row, kept for this host's records. */
const PEER_DRIVE_TARGET = z.object({ key: nonBlank, actor: z.string().min(1).nullable() });
const PEER_DRIVE = z.discriminatedUnion("action", [
  PEER_DRIVE_TARGET.extend({ action: z.literal("dispatch"), text: nonBlank, worker: WORKER_REQUEST.optional() }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("steer"), text: nonBlank }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("answer"), text: nonBlank, questionId: nonBlank.nullable() }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("model"), model: nonBlank }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("lifecycle"), request: LIFECYCLE_REQUEST }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("clear") }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("rename"), name: nonBlank }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("abort") }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("close") }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("reap") }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("pane"), pane: PANE_ACTION }),
  PEER_DRIVE_TARGET.extend({ action: z.literal("wait"), status: AGENT_STATE, timeoutMs: z.number().int().positive() }),
]);
export type PeerDrive = z.infer<typeof PEER_DRIVE>;
/** The far orchd's answer to a peer drive, in the shape the near verb answers its own caller. */
const PEER_DRIVE_RESULT = z.discriminatedUnion("action", [
  ACCEPTED.extend({ action: z.literal("dispatch") }),
  ACCEPTED.extend({ action: z.literal("steer") }),
  ACCEPTED.extend({ action: z.literal("answer") }),
  z.object({ action: z.literal("model"), ok: z.literal(true), applied: z.string() }),
  LIFECYCLE_OUTCOME.extend({ action: z.literal("lifecycle") }),
  z.object({ action: z.literal("clear"), ok: z.literal(true) }),
  CHROME_OUTCOME.extend({ action: z.literal("rename") }),
  z.object({ action: z.literal("abort"), aborted: ABORTED }),
  z.object({ action: z.literal("close"), outcome: SIGNAL_OUTCOME }),
  z.object({ action: z.literal("reap"), reaped: z.array(LEASE_RESULT) }),
  z.object({ action: z.literal("pane"), outcome: PANE_OUTCOME }),
  WAITED.extend({ action: z.literal("wait") }),
]);
export type PeerDriveResult = z.infer<typeof PEER_DRIVE_RESULT>;

const registerSessionResponse = z.object({
  id: z.string().min(1),
  label: z.string(),
  kind: z.literal("session"),
  unleased: z.array(ORPHAN),
  registrationWarning: z.string().optional(),
});

const tokenTotals = z.object({
  input: z.number().optional(),
  output: z.number().optional(),
  cacheRead: z.number().optional(),
  cacheWrite: z.number().optional(),
}) satisfies z.ZodType<TokenTotals>;

const SESSION_VIEW_ENTRY = z.object({
  role: z.enum(["user", "assistant", "tool"]),
  text: z.string().optional(),
  toolCalls: z.array(z.object({ name: z.string(), arg: z.string() })).readonly().optional(),
  tool: z.string().optional(),
  isError: z.boolean().optional(),
  timestamp: z.string().optional(),
}) satisfies z.ZodType<SessionViewEntry>;

const SESSION_VIEW = z.object({
  state: AGENT_STATE.optional(),
  model: z.string().optional(),
  provider: z.string().optional(),
  thinking: z.string().optional(),
  task: z.string().optional(),
  lastText: z.string().optional(),
  cost: z.number().optional(),
  tokens: tokenTotals.optional(),
  turns: z.number().optional(),
  entries: z.array(SESSION_VIEW_ENTRY).readonly().optional(),
}) satisfies z.ZodType<SessionView>;

const READ_MISSING = z.object({ kind: z.literal("missing"), reason: z.string() });

/** What a caller asks to read of one agent. */
const AGENT_READ = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("result") }),
  z.object({ kind: z.literal("tail"), lines: z.number().int().positive() }),
  z.object({ kind: z.literal("session") }),
  z.object({ kind: z.literal("screen"), lines: z.number().int().positive() }),
  z.object({
    kind: z.literal("log"),
    since: z.number().optional(),
    level: LOG_LEVEL.optional(),
    dispatch: nonBlank.optional(),
  }),
]) satisfies z.ZodType<AgentRead>;


/** The answer to an agent read, from the orchd whose store holds the agent. */
const AGENT_READING = z.discriminatedUnion("kind", [
  z.object({
    kind: z.literal("result"),
    lookup: z.discriminatedUnion("kind", [
      z.object({ kind: z.literal("found"), source: z.enum(RESULT_SOURCES), payload: z.unknown() }),
      READ_MISSING,
    ]),
  }),
  z.object({
    kind: z.literal("tail"),
    lookup: z.discriminatedUnion("kind", [
      z.object({ kind: z.literal("found"), sessionPath: z.string().nullable(), view: SESSION_VIEW }),
      READ_MISSING,
    ]),
  }),
  z.object({
    kind: z.literal("session"),
    lookup: z.discriminatedUnion("kind", [
      z.object({ kind: z.literal("found"), sessionPath: z.string(), view: SESSION_VIEW.nullable() }),
      READ_MISSING,
    ]),
  }),
  z.object({
    kind: z.literal("screen"),
    lookup: z.discriminatedUnion("kind", [z.object({ kind: z.literal("found"), handle: z.string(), text: z.string() }), PANE_ANSWER]),
  }),
  z.object({ kind: z.literal("log"), records: z.array(LOG_RECORD) }),
]) satisfies z.ZodType<AgentReading>;

const statusRow = z.object({
  key: z.string(),
  agentId: z.string().nullable().optional(),
  paneId: z.string().nullable(),
  managed: z.boolean(),
  owned: z.boolean(),
  kind: CALLER_KIND.nullable(),
  createdAt: z.number().nullable(),
  pid: z.number().nullable(),
  name: z.string().nullable(),
  tab: z.string().nullable(),
  agent: z.string().nullable(),
  form: AGENT_VIEW.shape.form,
  spawnedBy: z.string().nullable(),
  worktree: z.string().nullable(),
  branch: z.string().nullable(),
  cwd: z.string().nullable(),
  focused: z.boolean(),
  model: z.string(),
  state: z.string(),
  stateFallback: z.boolean(),
  exited: z.boolean(),
  alive: z.boolean(),
  cost: z.number(),
  ctxPercent: z.number().nullable(),
  task: z.string().nullable(),
  dispatchId: z.string().nullable(),
  lastText: z.string().nullable(),
  backendStatus: z.string().nullable(),
  backend: z.string().nullable(),
  bridgeAttached: z.boolean().nullable(),
  tokens: tokenTotals.nullable(),
  spaceId: z.string().nullable().optional(),
  rootAgentId: z.string().nullable().optional(),
  host: HOST_IDENTITY,
  hostOffline: z.object({ lastSeen: z.number().nullable() }).optional(),
  askedBy: z.string().nullable(),
  endReason: z.string().nullable(),
  warning: z.string().optional(),
  lease: z.object({ holderId: z.string(), holderAlive: z.boolean() }).nullable(),
  leaseKnown: z.boolean(),
}) satisfies z.ZodType<StatusRow>;

const fleetStatus = z.object({
  names: z.object({ agents: z.record(z.string(), z.string()), spaces: z.record(z.string(), z.string()) }),
  rows: z.array(statusRow),
}) satisfies z.ZodType<FleetStatus>;

const peerFleetStatus = fleetStatus.extend({ seq: z.number().int(), log: z.string() }) satisfies z.ZodType<PeerFleetStatus>;

export const RPC_PARAMS = {
  "daemon-status": z.undefined(),
  /** `stream` is the pid, on this machine, of a CLI stream (`orch events`, `orch monitor`) that
   *  `orch close --stream` ends; a subscriber that is not one leaves it out. */
  // `log` is the event log `since` was read from: a linked host's orchd sends both to resume.
  // `caller` names who watches, so orchd knows which agent has a stream open, and `verb` which
  // stream it is: a caller holds one `monitor` stream at a time.
  "subscribe-events": z.object({ since: z.number().int().optional(), log: z.string().optional(), stream: z.number().int().positive().optional(), verb: z.enum(STREAM_VERBS).optional(), caller: CALLER.optional() }),
  watch: z.object({ caller: CALLER, since: z.number().int().optional() }),
  "environment-labels": z.object({ id: nonBlank }),
  "peer-view": z.object({
    ownKey: nonBlank,
    keys: z.array(z.string()).optional(),
    allSpaces: z.boolean().optional(),
    projectRoot: z.string().optional(),
  }),
  notify: notifyParams,
  "report-status": z.object({ key: nonBlank, status: STATUS_PATCH }),
  "report-result": z.object({ key: nonBlank, result: RESULT_REPORT }),
  /** A prompt the agent's session took. `delivery` is the one that carried it; null when the
   *  prompt came from somewhere else: its launch, or a person at its terminal. */
  "report-prompt": z.object({ key: nonBlank, prompt: z.string(), delivery: z.object({ id: nonBlank, action: z.enum(["dispatch", "steer", "answer"]) }).nullable() }),
  /** Events of the agent's harness, as its extension saw them: each one's name in the harness's own words, when it happened, and a summary. */
  "report-harness-event": z.object({ key: nonBlank, events: z.array(z.object({ event: nonBlank, at: z.number().int(), summary: z.string() })).min(1) }),
  /** One tool call an agent is about to make. `command` is its shell command line, null for a
   *  tool that runs none. `env` is the read-only env of the agent's launch, raw: orchd reads it. */
  "tool-gate": z.object({ key: nonBlank, cwd: nonBlank, tool: nonBlank, input: z.unknown(), command: z.string().nullable(), env: z.record(z.string(), z.string()) }),
  /** `pid` is the caller's own process on this machine: orchd reads its identity from the OS. */
  "command-lock": z.object({ command: nonBlank, cwd: nonBlank, pid: z.number().int().positive(), agent: z.string().nullable(), held: z.array(z.string()), waitingSince: z.number() }),
  "command-unlock": z.object({ pid: z.number().int().positive() }),
  /** Add each text as one task, in order, under one scope and one set of options. All land or none do. */
  enqueue: z.object({
    enqueuedBy: nonBlank,
    texts: z.tuple([nonBlank]).rest(nonBlank),
    opts: TASK_OPTIONS,
    scope: z.object({ agentId: nonBlank.optional(), packId: nonBlank.optional(), spaceId: nonBlank.optional() }),
  }),
  status: z.object({ caller: z.string().nullable() }),
  attach: z.object({ key: nonBlank }),
  /** `worker` wraps the text in the worker header for that harness and context; absent sends it as written. */
  dispatch: GOVERNANCE.extend({ target: nonBlank, text: nonBlank, worker: WORKER_REQUEST.optional() }),
  steer: GOVERNANCE.extend({ target: nonBlank, text: nonBlank }),
  message: GOVERNANCE.extend({ from: nonBlank, target: nonBlank, text: nonBlank }),
  answer: GOVERNANCE.extend({ target: nonBlank, text: nonBlank, questionId: nonBlank.optional() }),
  "set-model": GOVERNANCE.extend({ target: nonBlank, model: nonBlank }),
  /** Reload or restart an agent's harness where it runs, and answer once its bridge is back. */
  lifecycle: GOVERNANCE.extend({ target: nonBlank, request: LIFECYCLE_REQUEST }),
  /** Re-read settings.json now, as an edit would. */
  "settings-reload": z.undefined(),
  /** The settings files as they stand: the install file, and `project`'s file when it has one.
   *  With `host`, that linked host's, read by its orchd. */
  "settings-read": GOVERNANCE.extend({ host: z.string().min(1).nullable(), project: z.string().min(1).nullable() }),
  /** One file's change: the text the client read and the text it made. orchd applies the keys
   *  that changed to the file as it is now. Null `project` is the install file. */
  "settings-write": GOVERNANCE.extend({ host: z.string().min(1).nullable(), project: z.string().min(1).nullable(), base: z.string().nullable(), next: z.string() }),
  "skills-install": GOVERNANCE.extend({ host: z.string().min(1).nullable(), store: z.string().min(1), link: z.array(z.string().min(1)) }),
  "prompt-entries": GOVERNANCE.extend({ host: z.string().min(1).nullable(), project: z.string().min(1).nullable(), change: PROMPT_CHANGE }),
  /** What each named harness says it can run, read by orchd through that harness's adapter. */
  "harness-catalogues": z.object({ harnesses: z.array(ADAPTER_ID), host: z.string().min(1).nullable() }),
  /** Forget every stored model catalogue and ask the harnesses again; answers once all have. */
  "catalogue-refresh": z.object({ host: z.string().min(1).nullable() }),
  /** Admit a model on a harness by orch's policy and orchd's catalogue. `agent` names the running
   *  agent the model is for, whose refusal points at a harness that offers it; null for a launch. */
  "admit-model": z.object({ harness: ADAPTER_ID, model: nonBlank, agent: nonBlank.nullable() }),
  /** Re-read settings.json, then rewrite each enabled harness's file the settings no longer match. */
  "harness-files-sync": z.undefined(),
  /** Run doctor's checks in orchd. `fix` applies every safe fix and each one those uncover;
   *  `only` narrows it to the named checks' fixes, destructive ones included, applied once. */
  /** `project` is the CLI's project directory: doctor checks its project file, never orchd's own directory. */
  doctor: z.object({ fix: z.boolean(), only: z.array(nonBlank).optional(), project: nonBlank }),
  /** Probe this machine for the selected harnesses' and plexers' binaries. */
  "setup-prerequisites": z.object({ adapters: z.array(ADAPTER_ID), backends: z.array(BACKEND_ID) }),
  /** Install the named missing prerequisites of the selected harnesses and plexers, in order. */
  "setup-install": z.object({ adapters: z.array(ADAPTER_ID), backends: z.array(BACKEND_ID), bins: z.array(nonBlank) }),
  /** Install each harness's integration, wire orch's bins onto PATH, point the entrypoint at the runtime. */
  "setup-integrate": z.object({ adapters: z.array(ADAPTER_ID), runtime: z.enum(ORCH_RUNTIMES), copy: z.boolean() }),
  /** Which notifiers this machine can deliver through. */
  "notifier-probe": z.object({ host: z.string().min(1).nullable() }),
  /** Which plexers are installed and usable on this machine. */
  "plexers-available": z.undefined(),
  /** Send a test event in this state to every configured sink. */
  "notify-test": z.object({ state: AGENT_STATE.exclude(["asking"]) }),
  "clear-session": GOVERNANCE.extend({ target: nonBlank }),
  /** Cancel an agent's current turn, wherever it runs. A kill verb: never gated by a lease. */
  abort: GOVERNANCE.extend({ target: nonBlank }),
  "spawn-headless": GOVERNANCE.extend({
    form: SPAWN_REGISTRATION.shape.form.nullable(),
    key: nonBlank,
    name: nonBlank,
    spawner: z.string().nullable(),
    worktree: agentWorktreeSchema.optional(),
    adapter: nonBlank,
    model: nonBlank,
    thinking: THINKING,
    /** The first prompt. Null only for a spawn on a linked host, whose agent idles there for a dispatch. */
    prompt: nonBlank.nullable(),
    /** The prompt's worker header, composed where the agent launches with its project's rules. Absent: the prompt is sent as written. */
    worker: WORKER_REQUEST.optional(),
    cwd: optionalText,
    /** The agent's project directory on the host that launches it. */
    project: nonBlank,
    /** Set for a read-only agent: the request. The host that launches builds its policy from its project. */
    readOnly: SPAWN_AGENT.shape.readOnly,
    /** A worker's session leaves out the tools that drive or watch other agents. */
    role: z.enum(AGENT_ROLES),
    /** The queue lane the agent drains; null for no lane. */
    lane: LANE.nullable(),
    /** A host from settings.hosts to run the agent on, over its link; absent runs it here. */
    host: nonBlank.optional(),
  }),
  /** Launch named agents for the caller, in its plexer on this machine, headless, or on a linked
   *  host. orchd admits the spawn, places it, and launches each agent; `plexer` is --plexer. */
  spawn: GOVERNANCE.extend({
    form: SPAWN_REGISTRATION.shape.form.nullable(),
    agents: z.array(SPAWN_AGENT).min(1),
    plexer: nonBlank.nullable(),
    cwd: nonBlank,
    tab: nonBlank.nullable(),
    space: nonBlank.nullable(),
    host: nonBlank.nullable(),
    worktree: SPAWN_WORKTREE,
    /** The queue lane every agent drains; null for no lane. */
    lane: LANE.nullable(),
  }),
  /** Convene a council: launch each member read-only, with its own directory under the council's
   *  as the one place it writes. `tab` is the members' tab; none takes the council's name. */
  "council-convene": GOVERNANCE.extend({
    ...COUNCIL,
    members: z.array(SPAWN_AGENT.omit({ prompt: true, readOnly: true })).min(1),
    form: SPAWN_REGISTRATION.shape.form.nullable(),
    plexer: nonBlank.nullable(),
    tab: nonBlank.nullable(),
    space: nonBlank.nullable(),
  }),
  /** Send a council's next round onto each member's conversation. `subject` is what the convener
   *  tells them: the subject, and from the second round what changed. */
  "council-round": GOVERNANCE.extend({ ...COUNCIL, subject: nonBlank }),
  /** Steer every member still writing a council's current round: one instruction, mid-round. */
  "council-steer": GOVERNANCE.extend({ ...COUNCIL, text: nonBlank }),
  /** Close a council and every member still running. */
  "council-close": GOVERNANCE.extend(COUNCIL),
  "council-scores": z.object(COUNCIL),
  /** Add one agent to an open tab of the caller's plexer, where the tiling planner puts it. */
  tile: GOVERNANCE.extend({
    tab: nonBlank,
    agent: SPAWN_AGENT.omit({ prompt: true, readOnly: true }),
    plexer: nonBlank.nullable(),
    cwd: nonBlank,
    worktree: SPAWN_WORKTREE,
  }),
  /** List, open, rename, close or focus a tab of the caller's plexer. */
  tab: GOVERNANCE.extend({ action: TAB_ACTION }),
  "agent-closed": GOVERNANCE.extend({ key: nonBlank }),
  /** Record an agent orch did not spawn, found in a pane on this machine, as the caller's: orchd
   *  reads the process that pane runs. Every other axis is the registration's. */
  "adopt-agent": SPAWN_REGISTRATION.omit({ process: true, placed: true, project: true }).extend({ backendId: nonBlank, handle: nonBlank }).extend(GOVERNANCE.shape),
  detach: GOVERNANCE.extend({ target: nonBlank }),
  adopt: GOVERNANCE.extend({ targets: z.array(nonBlank).optional(), all: z.boolean().optional() }),
  rename: GOVERNANCE.extend({ target: nonBlank, name: nonBlank }),
  reap: GOVERNANCE.extend({ target: nonBlank.optional(), dead: z.boolean().optional() }),
  "reap-candidates": GOVERNANCE,
  reclaim: GOVERNANCE.extend({ target: nonBlank, relaunch: RELAUNCH.optional() }),
  "set-handle": GOVERNANCE.extend({ target: nonBlank, handle: nonBlank }),
  /** Every space, with whether the plexer settings name holds a home for it. */
  spaces: z.undefined(),
  /** Focus a space's home in the plexer settings name. */
  "space-focus": z.object({ target: nonBlank }),
  /** Create a space, and its home in the plexer settings name when that plexer holds homes. */
  "space-create": GOVERNANCE.extend({ name: nonBlank, cwd: nonBlank }),
  "space-rename": GOVERNANCE.extend({ target: nonBlank, name: nonBlank }),
  "space-delete": GOVERNANCE.extend({ target: nonBlank }),
  grants: z.undefined(),
  hosts: z.undefined(),
  "host-check": z.object({ name: nonBlank }),
  "host-forget": z.object({ name: nonBlank }),
  /** The keys a host presents right now, for the human adding it to confirm. */
  "host-scan": z.object({ caller: CALLER, host: HostSchema }),
  /** Trust these keys for a host's links from now on, in place of any it presented before. */
  "host-trust": z.object({ caller: CALLER, host: HostSchema, keys: z.array(HOST_KEY) }),
  /** orch's public key, made the first time it is asked for, and how to authorize it on a host by hand. */
  "host-key": z.object({ host: HostSchema }),
  /** Log in to a host once as the person, in a terminal orchd holds under `key`, to put orch's key
   *  in place there. The login's screen streams on this connection, a snapshot first, and ends
   *  when the login does; letting go of it ends the login. */
  "host-authorize": z.object({ caller: CALLER, host: HostSchema, key: nonBlank, ...SCREEN_SIZE.shape }),
  /** From a linked host's orchd: whether each of these processes on this host is alive. */
  "peer-alive": z.object({ processes: z.array(HOSTED_PROCESS) }),
  /** From a linked host's orchd: a drive or kill verb on an agent it asked this host to run. */
  "peer-drive": PEER_DRIVE,
  /** From a linked host's orchd: read an agent it asked this host to run. */
  "peer-read": z.object({ key: nonBlank, read: AGENT_READ }),
  /** From a linked host's orchd: the pending questions of the agents it asked this host to run. */
  "peer-questions": z.object({}),
  /** The grant requests this host holds for the asking host's human to decide. */
  "peer-grants": z.object({}),
  /** The asking host's human decided request `id`. */
  "peer-grant": z.object({ id: nonBlank, decided: ORIGIN_DECISION }),
  /** From a linked host's orchd: the status rows of the agents it asked this host to run. */
  "peer-status": z.object({}),
  /** Read an agent's result or session tail wherever it runs: here, or over its host's link. */
  "agent-read": z.object({ caller: CALLER, key: nonBlank, read: AGENT_READ }),
  /** Work the pane an agent sits in, wherever it runs: here, or through its host's orchd. */
  "agent-pane": GOVERNANCE.extend({ target: nonBlank, action: PANE_ACTION }),
  /** Answer once an agent reports a state, or once the timeout passes, wherever it runs. */
  "agent-wait": z.object({ caller: CALLER, target: nonBlank, status: AGENT_STATE, timeoutMs: z.number().int().positive() }),
  /** Every finished agent's branch waiting for review, read on the host its worktree is on. */
  reviews: z.undefined(),
  /** Land an agent's branch on its base, or remove its worktree, on the host the worktree is on. */
  "agent-worktree": GOVERNANCE.extend({ key: nonBlank, action: z.enum(["land", "remove"]) }),
  /** From a linked host's orchd: review, land or remove the worktree of an agent it asked this host to run. */
  "peer-worktree": z.object({ key: nonBlank, action: z.enum(["review", "land", "remove"]) }),
  /** End every CLI stream (`orch events`, `orch monitor`) subscribed to this orchd. */
  "end-streams": z.undefined(),
  /** Stream an agent's screen on this connection, wherever it runs: from the holder here, or
   *  relayed from its host's orchd over the link. Screen lines follow until it ends or the
   *  connection closes, a snapshot first. The snapshot can arrive before the reply. */
  "attach-screen": z.object({ caller: CALLER, key: nonBlank, ...SCREEN_SIZE.shape }),
  /** From a linked host's orchd: stream the screen of an agent it asked this host to run. */
  "peer-attach-screen": z.object({ key: nonBlank, ...SCREEN_SIZE.shape }),
  /** Keystrokes for a screen this connection is attached to. */
  "screen-input": z.object({ key: nonBlank, data: z.string() }),
  /** The viewer's terminal size, for a screen this connection is attached to. */
  "screen-resize": z.object({ key: nonBlank, ...SCREEN_SIZE.shape }),
  /** Stop streaming one screen on this connection. The agent keeps running. */
  "screen-detach": z.object({ key: nonBlank }),
  grant: GOVERNANCE.extend({ target: nonBlank, decision: z.enum(["approve", "deny"]) }),
  /** garm asks for the challenge the human signs to approve one request. */
  "grant-challenge": GOVERNANCE.extend({ target: nonBlank }),
  /** garm sends the human's signature over that challenge, hex. */
  /** `orch grant test`: with `test` null, record a request that approves nothing; with the test's
   *  id, use its signed approval once. */
  "grant-test": GOVERNANCE.extend({ test: z.string().regex(/^[0-9a-f]{32}$/).nullable() }),
  "grant-signed": GOVERNANCE.extend({ target: nonBlank, nonce: z.string().regex(/^[0-9a-f]{64}$/), signature: z.string().regex(/^[0-9a-f]+$/) }),
  /** The signer orchd holds for this host, if any. */
  "grant-signer": z.undefined(),
  /** Set, change or turn off the signer. With one enrolled, it takes a `garm.signing` grant that signer signed. */
  "grant-signer-set": GOVERNANCE.extend({ to: z.enum(["orch", ...SIGNER_KINDS]), key: ENROLLED_KEY.nullable() }),
  "queue-list": z.object({ history: z.boolean() }),
  "queue-cancel": GOVERNANCE.extend({ target: nonBlank, by: nonBlank }),
  "queue-edit": GOVERNANCE.extend({ target: nonBlank, by: nonBlank, text: nonBlank }),
  "queue-take-on": GOVERNANCE.extend({ target: nonBlank, taker: nonBlank }),
  "queue-reap": GOVERNANCE.extend({ target: nonBlank, by: nonBlank }),
  "queue-intake": GOVERNANCE.extend({ by: nonBlank, agent: nonBlank.optional(), space: nonBlank.optional(), close: z.boolean() }),
  /** `worktreesIn` is a directory whose repository's orphan worktrees orchd cleans as well; null
   *  leaves worktrees alone. `all` discards the work an orphan still holds. */
  clean: GOVERNANCE.extend({ all: z.boolean(), worktreesIn: nonBlank.nullable() }),
  fleet: z.object({ skipBackends: z.boolean().optional() }).optional(),
  capacity: z.object({ packRootId: z.string().nullable().optional(), packSpace: z.string().nullable().optional() }),
  runs: z.object({ caller: CALLER, target: nonBlank.optional(), limit: z.number().int().positive().optional() }),
  run: z.object({ dispatchId: nonBlank }),
  "agent-status": z.object({ target: nonBlank }),
  "process-live": z.object({ target: nonBlank }),
  "resolve-target": z.object({ caller: CALLER, target: nonBlank, all: z.boolean().optional(), crossSpace: z.boolean().optional() }),
  self: z.object({ caller: CALLER }),
  "resolve-lifecycle": z.object({ caller: CALLER, target: nonBlank }),
  "close-targets": z.object({ caller: CALLER, targets: z.array(nonBlank), all: z.boolean() }),
  /** The agents the caller holds an open lease on; `live` keeps only those not known dead. */
  "owned-agents": z.object({ caller: CALLER, live: z.boolean() }),
  orphans: z.object({}),
  orchs: z.object({ caller: CALLER }),
  /** One mail the caller sent or received, by its id or the start of it. */
  "mail-text": z.object({ caller: CALLER, code: nonBlank }),
  question: AGENT_NOTICE,
  "drop-question": z.object({ agentId: nonBlank, questionId: nonBlank }),
  "await-answer": z.object({ agentId: nonBlank, questionId: nonBlank, waitMs: z.number().int().positive() }),
  questions: z.object({ caller: CALLER, all: z.boolean().optional() }),
  ack: z.object({ id: nonBlank }),
  "control-outcome": z.object({
    id: nonBlank,
    key: nonBlank,
    command: nonBlank,
    requested: z.record(z.string(), z.unknown()).optional(),
    applied: z.object({ model: z.string(), thinking: THINKING.optional() }).optional(),
    error: z.string().optional(),
  }),
  reload: z.undefined(),
  /** What orch's release channel points at, against the installed orch. */
  "update-check": z.undefined(),
  /** Install `version`, the release the human confirmed, then restart orchd on it. */
  update: GOVERNANCE.extend({ version: nonBlank }),
  "register-session": SESSION_CLAIM,
  "claim-identity": SESSION_CLAIM.extend({ id: z.string(), sessionToken: z.string() }),
  /** Bind this connection to another host's orchd. Sent by `orch host serve` on this host,
   *  which reads the origin from its forced command and the token from this orchd. */
  "peer-hello": z.object({ origin: HOST_ID, token: z.string().min(1) }),
} as const;

export const RPC_RESULTS = {
  "daemon-status": z.object({
    pid: z.number(),
    startedAt: z.string(),
    uptimeSec: z.number(),
    codeHash: z.string(),
    socket: z.string(),
    tcpEndpoint: z.string().optional(),
    subsystems: z.object({ workLoop: SUBSYSTEM, livenessTick: SUBSYSTEM, settingsWatch: SUBSYSTEM }),
    /** How many agents' PTYs this orchd holds: each ends when orchd stops. */
    held: z.number().int().nonnegative(),
  }),
  "subscribe-events": z.object({ subscribed: z.literal(true) }),
  watch: z.object({ watching: z.literal(true), seq: z.number().int() }),
  "environment-labels": PANE_LABELS.nullable(),
  "peer-view": PEER_VIEW,
  notify: OK,
  "report-status": OK,
  "report-result": OK,
  "report-prompt": OK,
  "report-harness-event": OK,
  "tool-gate": z.discriminatedUnion("ruling", [
    z.object({ ruling: z.literal("run") }),
    z.object({ ruling: z.literal("refuse"), reason: z.string() }),
    /** The call runs `command` in place of its own, and may wait `lockWaitMs` for the lock first. */
    z.object({ ruling: z.literal("lock"), command: z.string(), lockWaitMs: z.number() }),
  ]),
  "command-lock": z.discriminatedUnion("verdict", [
    z.object({ verdict: z.literal("run"), patterns: z.array(z.string()) }),
    z.object({ verdict: z.literal("wait"), pattern: z.string(), holder: z.string(), since: z.number() }),
    z.object({ verdict: z.literal("gave-up"), pattern: z.string(), holder: z.string(), waitedMs: z.number() }),
  ]),
  "command-unlock": OK,
  enqueue: z.object({ tasks: z.tuple([TASK.shape.task]).rest(TASK.shape.task) }),
  status: fleetStatus,
  attach: z.object({ attached: z.literal(true), open: z.number() }),
  dispatch: ACCEPTED,
  steer: ACCEPTED,
  message: ACCEPTED,
  answer: ACCEPTED,
  /** `backend` is the environment the agent runs in where it was spawned: a held PTY when a
   *  peer asked, a detached process otherwise. */
  "spawn-headless": z.object({ form: SPAWN_REGISTRATION.shape.form, key: z.string(), backend: BACKEND_ID, handle: z.string(), process: HOSTED_PROCESS }),
  "set-model": z.object({ ok: z.literal(true), applied: z.string() }),
  lifecycle: LIFECYCLE_OUTCOME,
  "settings-reload": OK,
  "settings-read": z.object({
    host: z.string().nullable(),
    install: z.object({ file: z.string(), text: z.string().nullable() }),
    project: z.object({ directory: z.string(), file: z.string(), text: z.string().nullable() }).nullable(),
  }),
  "settings-write": z.object({ host: z.string().nullable(), file: z.string(), text: z.string(), rewrote: z.array(z.string()) }),
  "skills-install": z.object({ host: z.string().nullable(), placed: z.array(z.string()) }),
  "prompt-entries": z.object({ host: z.string().nullable(), file: z.object({ kind: z.enum(["default", "named"]), path: z.string() }), entries: z.array(z.string()) }),
  /** `error` is why a harness could not list its models; its `models` are then empty. */
  /** `suggested` is the model the harness launches on by default; `compaction` is whether it takes a compaction point. */
  "harness-catalogues": z.object({ catalogues: z.array(z.object({ id: ADAPTER_ID, models: z.array(HARNESS_MODEL), suggested: z.string().nullable(), compaction: z.boolean(), signIn: z.string().nullable(), error: z.string().nullable() })) }),
  "catalogue-refresh": OK,
  /** The spec the model runs as, and whether a running session of the harness can change model. */
  "admit-model": z.object({ model: z.string(), takesModel: z.boolean() }),
  /** The harness files rewritten. */
  "harness-files-sync": z.object({ written: z.array(z.string()) }),
  /** `changes` are the fixes applied, in order. */
  doctor: z.object({ results: z.array(CHECK_FINDING), changes: z.array(z.string()) }),
  /** `lines` are what the probe found, one per binary, for the CLI to print. */
  "setup-prerequisites": z.object({ lines: z.array(z.string()), missing: z.array(z.object({ bin: z.string(), cmd: z.string() })), skillDirs: z.array(z.string()) }),
  "setup-install": z.object({ lines: z.array(z.string()) }),
  /** `gaps` are integrations expected and not installed; `smokeBlocker` is why a smoke cannot run here. */
  "setup-integrate": z.object({ lines: z.array(z.string()), gaps: z.array(z.string()), smokeBlocker: z.string().nullable() }),
  "notifier-probe": z.object({ choices: z.array(NOTIFIER_CHOICE) }),
  "plexers-available": z.object({ plexers: z.array(BACKEND_ID), recommended: z.array(BACKEND_ID) }),
  /** One entry per configured sink, named as `orch settings notify` names it. */
  "notify-test": z.object({ results: z.array(z.object({ sink: z.string(), ok: z.boolean() })) }),
  "clear-session": OK,
  abort: ABORTED,
  spawn: z.discriminatedUnion("outcome", [ENVIRONMENT_ANSWER, SPAWNED]),
  "council-convene": z.discriminatedUnion("outcome", [
    ENVIRONMENT_ANSWER,
    z.object({ outcome: z.literal("convened"), directory: z.string(), scale: z.number().int().positive(), spawned: SPAWNED }),
  ]),
  "council-round": z.object({
    round: z.number().int().positive(),
    stop: COUNCIL_STOP,
    ...COUNCIL_SENT,
  }),
  "council-steer": z.object({
    round: z.number().int().positive(),
    ...COUNCIL_SENT,
    /** The members that had finished the round already, so the steer did not go to them. */
    finished: z.array(z.string()),
  }),
  "council-close": z.object({ closed: z.array(z.string()) }),
  "council-scores": z.object({ name: z.string(), directory: z.string(), scale: z.number().int().positive(), stop: COUNCIL_STOP, stopped: z.string().nullable(), closedAt: z.number().nullable(), members: z.array(z.string()), reviews: z.array(COUNCIL_REVIEW) }),
  /** The tab's tiling after the agent landed: each place, the name it shows, and its size. */
  tile: z.discriminatedUnion("outcome", [
    ENVIRONMENT_ANSWER,
    z.object({
      outcome: z.literal("tiled"),
      tab: z.string(),
      agent: SPAWNED_AGENT,
      harness: HARNESS_TRAITS,
      layout: z.array(z.object({ handle: z.string(), name: z.string(), size: z.string() })),
    }),
  ]),
  /** `done` names the tab a rename, close or focus acted on, with its label before the act. */
  tab: z.discriminatedUnion("kind", [
    z.object({ kind: z.literal("answer"), reason: z.literal("no-environment-role"), text: z.string() }),
    z.object({ kind: z.literal("list"), tabs: z.array(BACKEND_GROUP) }),
    z.object({ kind: z.literal("created"), group: BACKEND_GROUP, rootHandle: z.string() }),
    z.object({ kind: z.literal("done"), tab: z.object({ id: z.string(), label: z.string().nullable() }) }),
  ]),
  "agent-closed": z.object({ outcome: SIGNAL_OUTCOME }),
  "adopt-agent": OK,
  detach: LEASE_RESULT.extend({ released: z.boolean() }),
  adopt: z.object({ results: z.array(LEASE_RESULT.extend({ adopted: z.boolean() })) }),
  rename: LEASE_RESULT.extend(CHROME_OUTCOME.shape),
  reap: z.object({ reaped: z.array(LEASE_RESULT) }),
  "reap-candidates": z.object({ candidates: z.array(REAP_CANDIDATE) }),
  reclaim: OK,
  "set-handle": OK,
  spaces: z.object({ spaces: z.array(SPACE_LISTING) }),
  "space-focus": z.discriminatedUnion("outcome", [
    ENVIRONMENT_ANSWER,
    z.object({ outcome: z.literal("focused"), space: SPACE_ROW }),
  ]),
  /** `home` says what became of the space's home in the caller's plexer. */
  "space-create": SPACE_ROW.extend({ home: z.enum(["none", "created"]) }),
  "space-rename": SPACE_ROW.extend({ previousName: z.string(), home: z.enum(["none", "renamed"]) }),
  "space-delete": SPACE_ROW.extend({ home: z.enum(["none", "closed"]) }),
  grants: z.object({ requests: z.array(GRANT_REQUEST.extend({ host: z.string().nullable() })), unreachable: z.array(z.object({ host: z.string(), reason: z.string() })) }),
  hosts: z.object({ hosts: z.array(HOST_LINK_VIEW) }),
  "host-check": HOST_LINK_VIEW,
  "host-forget": z.object({ name: z.string() }),
  /** `windows` says the host's ssh server announced itself as Windows OpenSSH. */
  "host-scan": z.object({ keys: z.array(HOST_KEY), windows: z.boolean() }),
  "host-trust": OK,
  /** `where` and `command` are the step a person takes on the host to authorize the key by hand. */
  "host-key": z.object({ publicKey: z.string(), where: z.string(), command: z.string() }),
  "host-authorize": OK,
  "peer-alive": z.object({ alive: z.array(z.boolean()) }),
  "peer-drive": PEER_DRIVE_RESULT,
  "peer-read": AGENT_READING,
  "peer-questions": z.object({ questions: z.array(PENDING_QUESTION_VIEW) }),
  "peer-grants": z.object({ requests: z.array(GRANT_REQUEST) }),
  "peer-grant": z.object({ id: z.string(), expiresAt: z.number().nullable() }),
  "peer-status": peerFleetStatus,
  /** `host` names the linked host the agent runs on; null when it runs here. */
  "agent-read": z.object({ host: z.string().nullable(), reading: AGENT_READING }),
  "agent-pane": PANE_OUTCOME,
  "agent-wait": WAITED,
  "end-streams": z.object({ ended: z.number().int().nonnegative() }),
  reviews: z.object({ reviews: z.array(REVIEW_ITEM) }),
  "agent-worktree": WORKTREE_ACTED,
  "peer-worktree": WORKTREE_ACTED,
  /** `host` names the linked host the agent runs on; null when it runs here. */
  "attach-screen": z.object({ host: z.string(), linked: z.boolean() }),
  "peer-attach-screen": OK,
  "screen-input": OK,
  "screen-resize": OK,
  "screen-detach": OK,
  grant: z.object({ id: z.string(), decision: z.enum(["approve", "deny"]), expiresAt: z.number().nullable() }),
  "grant-challenge": z.object({ id: z.string(), nonce: z.string(), action: z.object({ kind: z.string(), params: z.record(z.string(), z.string()) }), expiresAt: z.number(), signer: SIGNER_VIEW }),
  "grant-signed": z.object({ id: z.string(), expiresAt: z.number() }),
  "grant-test": z.discriminatedUnion("state", [
    z.object({ state: z.literal("asked"), requestId: z.string(), test: z.string(), signer: SIGNER_KIND }),
    z.object({ state: z.literal("used"), accepted: z.boolean() }),
  ]),
  /** null: the human has not chosen, and no grant is approved. */
  "grant-signer": z.object({ signing: SIGNING_VIEW.nullable() }),
  "grant-signer-set": z.discriminatedUnion("state", [
    z.object({ state: z.literal("needs-approval"), requestId: z.string() }),
    z.object({ state: z.literal("ready"), keyName: z.string() }),
    z.object({ state: z.literal("set"), signing: SIGNING_VIEW }),
  ]),
  "queue-list": z.object({ tasks: z.array(TASK_REC) }),
  "queue-cancel": TASK,
  "queue-edit": TASK,
  "queue-take-on": TASK,
  "queue-reap": OK,
  "queue-intake": z.object({ intakes: z.array(PACK_INTAKE_REC) }),
  clean: z.object({ malformed: z.array(z.string()), closed: z.number(), reaped: z.array(z.string()), removed: z.array(z.string()), liveHolders: z.array(z.string()), worktrees: WORKTREES_CLEANED.nullable() }),
  fleet: z.object({ views: z.array(AGENT_VIEW), presence: z.array(PRESENCE_ENTRY), entities: z.array(ENTITY) }),
  capacity: z.object({
    packs: z.array(z.object({ root: z.object({ id: z.string(), name: z.string() }), used: z.number(), cap: z.number() })).readonly(),
    spaces: z.array(z.object({ name: z.string(), used: z.number(), cap: z.number().nullable() })).readonly(),
    total: z.object({ host: z.string(), used: z.number(), cap: z.number().nullable() }),
  }) satisfies z.ZodType<FleetCapacity>,
  runs: z.object({ runs: z.array(RUN_RECORD) }),
  run: z.object({ run: RUN_RECORD.nullable() }),
  "agent-status": z.object({ status: AGENT_STATUS_ROW.nullable() }),
  "process-live": z.object({ live: z.boolean() }),
  "resolve-target": z.object({ entity: ENTITY, view: AGENT_VIEW.nullable(), holder: z.string().nullable(), callerOwns: z.boolean() }),
  self: z.object({ id: z.string().nullable(), kind: CALLER_KIND, space: z.string().nullable(), view: AGENT_VIEW.nullable(), depth: z.number().int().nonnegative(), stored: STORED_IDENTITY.nullable() }),
  "resolve-lifecycle": z.object({ entity: ENTITY, key: z.string(), view: AGENT_VIEW.nullable(), place: LIFECYCLE_PLACE, holder: z.string().nullable(), callerOwns: z.boolean() }),
  "close-targets": z.object({ targets: z.array(CLOSE_TARGET), refusal: z.string().nullable() }),
  "owned-agents": z.object({ keys: z.array(z.string()) }),
  orphans: z.object({ agents: z.array(ORPHAN) }),
  orchs: z.object({ orchs: z.array(PEER_ORCH) }),
  "mail-text": z.object({ id: z.string(), text: z.string() }),
  question: OK,
  "drop-question": OK,
  "await-answer": z.discriminatedUnion("state", [
    z.object({ state: z.literal("answered"), answer: z.string(), optionId: z.string().nullable() }),
    z.object({ state: z.literal("dropped") }),
    z.object({ state: z.literal("pending") }),
  ]),
  ack: OK,
  "control-outcome": OK,
  reload: OK,
  "update-check": z.object({ name: z.string(), installed: z.string(), latest: z.string(), channel: z.string(), newer: z.boolean() }),
  update: z.object({ installed: z.string(), updated: z.boolean() }),
  questions: z.object({ questions: z.array(PENDING_QUESTION_VIEW) }),
  "register-session": registerSessionResponse,
  "claim-identity": z.object({ id: z.string() }),
  "peer-hello": HOST_GREETING,
} as const;

/** The names the JSON export (scripts/protocol/export.ts) gives the shapes more than one method
 *  carries: each lands in `$defs` once under its name, and another language's types take it.
 *  A shape left out is inlined where it is used. */
const WIRE_NAMES: readonly (readonly [z.ZodType, string])[] = [
  [ADAPTER_ID, "AdapterId"],
  [AGENT_STATE, "AgentState"],
  [BACKEND_ID, "BackendId"],
  [WORKTREE_PROVIDER, "WorktreeProvider"],
  [SIGNER_KIND, "SignerKind"],
  [SIGNAL_OUTCOME, "SignalOutcome"],
  [LOG_LEVEL, "LogLevel"],
  [CALLER_KIND, "CallerKind"],
  [FORM_ID, "FormId"],
  [LIVENESS_STATE, "Liveness"],
  [HOST_OS, "HostOs"],
  [THINKING, "ThinkingLevel"],
  [HOST_IDENTITY, "HostIdentity"],
  [AGENT_STATUS_ROW, "AgentStatusRow"],
  [PRESENCE_ENTRY, "PresenceEntry"],
  [AGENT_VIEW, "AgentView"],
  [ENTITY, "Entity"],
  [RUN_RECORD, "RunRecord"],
  [HostSchema, "Host"],
  [LOG_RECORD, "LogRecord"],
  [TASK_OPTIONS, "TaskOptions"],
  [TASK_ATTEMPT_REC, "TaskAttempt"],
  [TASK_REC, "Task"],
  [TASK, "TaskEnvelope"],
  [PACK_INTAKE_REC, "PackIntake"],
  [PANE_LABELS, "PaneLabels"],
  [QUESTION_OPTION, "QuestionOption"],
  [AGENT_NOTICE, "AgentNotice"],
  [PENDING_QUESTION_VIEW, "PendingQuestion"],
  [DRIVE_STATE, "DriveState"],
  [PEER_STATUS, "PeerStatus"],
  [PEER_VIEW_PEER, "PeerViewPeer"],
  [PEER_VIEW, "PeerView"],
  [agentWorktreeSchema, "AgentWorktree"],
  [CALLER_SESSION, "CallerSession"],
  [PROCESS_INSTANCE, "ProcessInstance"],
  [HOSTED_PROCESS, "HostedProcess"],
  [CALLER, "Caller"],
  [GOVERNANCE, "Governance"],
  [HOST_GREETING, "HostGreeting"],
  [HOST_LINK_VIEW, "HostLinkView"],
  [STORED_IDENTITY, "StoredIdentity"],
  [PROMPT_CHANGE, "PromptChange"],
  [WORKER_HEADER_CONTEXT, "WorkerHeaderContext"],
  [WORKER_REQUEST, "WorkerRequest"],
  [RELAUNCH, "Relaunch"],
  [STATUS_PATCH, "StatusPatch"],
  [RESULT_REPORT, "ResultReport"],
  [SESSION_CLAIM, "SessionClaim"],
  [LEASE_RESULT, "LeaseResult"],
  [SPAWN_AGENT, "SpawnAgent"],
  [SPAWNED_AGENT, "SpawnedAgent"],
  [HARNESS_TRAITS, "HarnessTraits"],
  [BACKEND_GROUP, "BackendGroup"],
  [TAB_ACTION, "TabAction"],
  [ENVIRONMENT_ANSWER, "EnvironmentAnswer"],
  [SPAWNED, "Spawned"],
  [COUNCIL_REVIEW, "CouncilReview"],
  [COUNCIL_STOP, "CouncilStop"],
  [LIFECYCLE_PLACE, "LifecyclePlace"],
  [HOST_KEY, "HostKey"],
  [CLOSE_TARGET, "CloseTarget"],
  [REAP_CANDIDATE, "ReapCandidate"],
  [SPACE_ROW, "SpaceRow"],
  [SPACE_LISTING, "SpaceListing"],
  [GRANT_REQUEST, "GrantRequest"],
  [ENROLLED_KEY, "EnrolledKey"],
  [SIGNER_VIEW, "SignerView"],
  [SIGNING_VIEW, "SigningView"],
  [OK, "Ok"],
  [HARNESS_MODEL, "HarnessModel"],
  [ACCEPTED, "Accepted"],
  [SUBSYSTEM, "Subsystem"],
  [CHECK_FINDING, "CheckFinding"],
  [NOTIFIER_CHOICE, "NotifierChoice"],
  [ORPHAN, "Orphan"],
  [PEER_ORCH, "PeerOrch"],
  [ABORTED, "Aborted"],
  [PANE_ANSWER, "PaneAnswer"],
  [PANE_ACTION, "PaneAction"],
  [PANE_OUTCOME, "PaneOutcome"],
  [LIFECYCLE_REQUEST, "LifecycleRequest"],
  [LIFECYCLE_OUTCOME, "LifecycleOutcome"],
  [WAITED, "Waited"],
  [WORKTREE_REVIEW, "WorktreeReview"],
  [REVIEW_ITEM, "ReviewItem"],
  [WORKTREE_ACTED, "WorktreeActed"],
  [WORKTREE_CLEANED, "WorktreeCleaned"],
  [WORKTREES_CLEANED, "WorktreesCleaned"],
  [PEER_DRIVE, "PeerDrive"],
  [PEER_DRIVE_RESULT, "PeerDriveResult"],
  [registerSessionResponse, "RegisteredSession"],
  [tokenTotals, "TokenTotals"],
  [SESSION_VIEW_ENTRY, "SessionViewEntry"],
  [SESSION_VIEW, "SessionView"],
  [READ_MISSING, "ReadMissing"],
  [AGENT_READ, "AgentRead"],
  [AGENT_READING, "AgentReading"],
  [statusRow, "StatusRow"],
  [fleetStatus, "FleetStatus"],
  [peerFleetStatus, "PeerFleetStatus"],
];
for (const [schema, id] of WIRE_NAMES) z.globalRegistry.add(schema, { id });

export type RpcMethod = keyof typeof RPC_PARAMS;
export type ParamsOf<M extends RpcMethod> = z.infer<(typeof RPC_PARAMS)[M]>;
export type ResultOf<M extends RpcMethod> = z.infer<(typeof RPC_RESULTS)[M]>;

/** A reply's result is the schema's type. orchd checked the data when it entered;
 *  the client that dialed its token does not check it again on the way out. */
export function daemonResult<M extends RpcMethod>(_method: M, value: unknown): ResultOf<M> {
  return value as ResultOf<M>;
}

export function isRpcMethod(value: unknown): value is RpcMethod {
  return typeof value === "string" && Object.prototype.hasOwnProperty.call(RPC_PARAMS, value);
}

export type GovernedMethod =
  | "dispatch" | "steer" | "message" | "answer" | "set-model" | "lifecycle" | "clear-session" | "abort" | "spawn-headless" | "spawn" | "tile" | "tab" | "council-convene" | "council-round" | "council-steer" | "council-close"
  | "agent-closed" | "agent-pane" | "agent-worktree" | "adopt-agent" | "detach" | "adopt" | "rename" | "reap" | "reap-candidates" | "reclaim" | "set-handle"
  | "space-create" | "space-rename" | "space-delete" | "grant" | "grant-challenge" | "grant-signed" | "grant-test" | "grant-signer-set" | "update"
  | "queue-cancel" | "queue-edit" | "queue-take-on" | "queue-reap" | "queue-intake" | "clean" | "settings-read" | "settings-write" | "skills-install" | "prompt-entries";
/** Methods that say who is on the other end of a connection. The RPC server answers them
 *  itself, because what they decide belongs to the connection, not to a handler. */
export type IdentityMethod = "register-session" | "claim-identity" | "peer-hello";

/** Another host's `orch status --json`, read off its stdout: the one status payload that crosses a trust boundary. */
export function isFleetStatus(value: unknown): value is FleetStatus {
  return fleetStatus.safeParse(value).success;
}


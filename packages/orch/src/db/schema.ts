import { and, eq, exists, isNotNull, isNull, notExists, or, sql, type SQL } from "drizzle-orm";
import type { AnySQLiteColumn } from "drizzle-orm/sqlite-core";
import { QueryBuilder, alias, check, index, integer, primaryKey, real, sqliteTable, sqliteView, text, uniqueIndex } from "drizzle-orm/sqlite-core";
import { CALLER_KINDS } from "../types/policy.ts";
import { WORKTREE_PROVIDER_IDS } from "../types/worktree.ts";
import type { HostId } from "../types/host.ts";

/**
 * Every table, typed.
 *
 * The ONE definition of the store: every table, index, check and view. Nothing
 * is declared on top of this file and nothing is applied beside it — drizzle-kit
 * generates the whole schema from here, and `connection.ts` only applies what it
 * generated.
 *
 * What this file buys is the thing raw sqlite cannot: results that are typed
 * instead of `unknown`, so no store module has to cast a row into shape. Rule 13
 * bans those casts and this is what removes the need for them.
 *
 * The two halves are pinned together by a test comparing these definitions to
 * `PRAGMA table_info` for every table, so a drift fails the gate rather than a
 * query at run time.
 */

// ── runtime operational tables ───────────────────────────────────────────────

export const outbox = sqliteTable("outbox", {
  id: text("id").notNull().primaryKey(),
  target: text("target").notNull(),
  payload: text("payload").notNull(),
  state: text("state").notNull(),
  attempts: integer("attempts").notNull().default(0),
  createdAt: integer("created_at").notNull(),
  nextAttemptAt: integer("next_attempt_at").notNull().default(0),
}, (table) => [index("outbox_pending").on(table.state, table.nextAttemptAt)]);

/** What an agent did with a control command. `error` NULL means it applied. */
export const controlOutcomes = sqliteTable("control_outcomes", {
  id: text("id").notNull().primaryKey(),
  agentId: text("agent_id").notNull(),
  command: text("command").notNull(),
  requested: text("requested").notNull(),
  settledAt: integer("settled_at").notNull(),
  error: text("error"),
}, (table) => [index("control_outcomes_agent").on(table.agentId, table.settledAt)]);

/** An agent's question to the human. `answered_at` NULL means still pending;
 * `answer` NULL on a settled row means it was superseded or cancelled, never answered. An agent may have several pending. */
export const questions = sqliteTable("questions", {
  id: text("id").notNull().primaryKey(),
  agentId: text("agent_id").notNull(),
  question: text("question").notNull(),
  askedAt: integer("asked_at").notNull(),
  answeredAt: integer("answered_at"),
  answer: text("answer"),
}, (table) => [index("questions_pending").on(table.agentId, table.answeredAt)]);

/** The choices an agent offered with a question, in the order it offered them. A question
 *  with no rows takes free text. */
export const questionOptions = sqliteTable("question_options", {
  questionId: text("question_id").notNull().references(() => questions.id, { onDelete: "cascade" }),
  position: integer("position").notNull(),
  optionId: text("option_id").notNull(),
  label: text("label").notNull(),
  kind: text("kind").notNull(),
}, (table) => [primaryKey({ columns: [table.questionId, table.position] })]);

export const catalogues = sqliteTable("catalogues", {
  command: text("command").notNull().primaryKey(),
  binary: text("binary"),
  at: integer("at").notNull(),
  stdout: text("stdout").notNull(),
});

export const events = sqliteTable("events", {
  seq: integer("seq").primaryKey({ autoIncrement: true }),
  ts: integer("ts").notNull(),
  payload: text("payload").notNull(),
});

export const runs = sqliteTable("runs", {
  dispatchId: text("dispatch_id").notNull().primaryKey(),
  agentKey: text("agent_key").notNull(),
  adapter: text("adapter"),
  model: text("model"),
  space: text("space"),
  task: text("task"),
  state: text("state").notNull(),
  startedAt: integer("started_at").notNull(),
  finishedAt: integer("finished_at"),
  tokensIn: integer("tokens_in"),
  tokensOut: integer("tokens_out"),
  cacheRead: integer("cache_read"),
  cacheWrite: integer("cache_write"),
  cost: real("cost"),
  turns: integer("turns"),
  result: text("result"),
  lastError: text("last_error"),
}, (table) => [index("runs_agent_started").on(table.agentKey, table.startedAt)]);

// ── lookup tables ────────────────────────────────────────────────────────────

export const harnesses = sqliteTable("harnesses", {
  id: text("id").notNull().primaryKey(),
  name: text("name").notNull(),
  enabledAt: integer("enabled_at"),
});

export const plexers = sqliteTable("plexers", {
  id: text("id").notNull().primaryKey(),
  name: text("name").notNull(),
  enabledAt: integer("enabled_at"),
});

export const hosts = sqliteTable("hosts", {
  id: text("id").$type<HostId>().notNull().primaryKey(),
  name: text("name").notNull(),
  os: text("os").notNull(),
  createdAt: integer("created_at").notNull(),
}, (table) => [check("hosts_os", sql`${table.os} IN ('linux','windows','darwin')`)]);

export const hostPlexers = sqliteTable("host_plexers", {
  hostId: text("host_id").$type<HostId>().notNull().references(() => hosts.id, { onDelete: "cascade" }),
  plexerId: text("plexer_id").notNull().references(() => plexers.id),
  since: integer("since").notNull(),
  until: integer("until"),
  version: text("version").notNull(),
}, (table) => [
  primaryKey({ columns: [table.hostId, table.plexerId, table.since] }),
  uniqueIndex("one_install").on(table.hostId, table.plexerId).where(sql`until IS NULL`),
  check("host_plexers_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

/** The name `settings.hosts` gives a host, bound to the id that host first answered as.
 *  A route that later answers as another id reached a different machine and is refused. */
export const hostNames = sqliteTable("host_names", {
  name: text("name").notNull().primaryKey(),
  hostId: text("host_id").$type<HostId>().notNull().references(() => hosts.id, { onDelete: "cascade" }),
  boundAt: integer("bound_at").notNull(),
});

/** Each stretch of time orch held a live link to another host's orch. Open while the link
 *  is up; `last_seen` is the last instant the far side answered, so a link orchd never
 *  closed (it died) still says when it was last known up. */
export const hostLinks = sqliteTable("host_links", {
  hostId: text("host_id").$type<HostId>().notNull().references(() => hosts.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  lastSeen: integer("last_seen").notNull(),
}, (table) => [
  primaryKey({ columns: [table.hostId, table.since] }),
  uniqueIndex("one_open_link").on(table.hostId).where(sql`until IS NULL`),
  check("host_links_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
  check("host_links_seen", sql`${table.lastSeen} >= ${table.since}`),
]);

/** This orchd's place in each linked host's event log: the far orchd's own sequence number of
 *  the last event taken, and the log it was read from. A dropped link resumes right after it
 *  only while the far orchd still writes that same log; against any other, the position means
 *  nothing and is dropped. A cell, moved as events arrive. No row: no place held in that
 *  host's log, so this orchd reloads the state of its agents there before it follows again. */
export const hostEventCursors = sqliteTable("host_event_cursors", {
  hostId: text("host_id").$type<HostId>().notNull().primaryKey().references(() => hosts.id, { onDelete: "cascade" }),
  seq: integer("seq").notNull(),
  log: text("log").notNull(),
});

/** This store's own identity: one row, minted the first time it is asked for. A store rebuilt
 *  from nothing mints another, so a place another host holds in the old store's event log is
 *  known not to continue in this one, even when the sequence numbers overlap. */
export const storeIdentity = sqliteTable("store_identity", {
  id: text("id").notNull().primaryKey(),
  createdAt: integer("created_at").notNull(),
});

export const spaces = sqliteTable("spaces", {
  id: text("id").notNull().primaryKey(),
  name: text("name").notNull(),
  createdBy: text("created_by").references((): AnySQLiteColumn => agents.id),
  createdAt: integer("created_at").notNull(),
});

// ── the agent hub ────────────────────────────────────────────────────────────

export const agents = sqliteTable("agents", {
  id: text("id").notNull().primaryKey(),
  spawnedBy: text("spawned_by").references((): AnySQLiteColumn => agents.id),
  rootAgentId: text("root_agent_id").notNull().references((): AnySQLiteColumn => agents.id),
  harnessId: text("harness_id").notNull().references(() => harnesses.id),
  name: text("name").notNull(),
  label: text("label"),
  /** IMMUTABLE provenance: written once by the path that made the row, never derived. */
  kind: text("kind", { enum: CALLER_KINDS }).notNull(),
  /** IMMUTABLE. The harness session this agent IS, as that harness names it
   *  (`AgentAdapter.sessionIdEnv`). It is the only stable key a driving session
   *  has: the `orch` CLI is short-lived, so anything derived from the process
   *  tree mints a new identity on every invocation. NULL = not a harness
   *  session (a spawned worker), never a sentinel. */
  sessionToken: text("session_token"),
  /** The instant the spawned agent first claimed its minted id through the daemon; NULL = never claimed, never a sentinel. */
  claimedAt: integer("claimed_at"),
  createdAt: integer("created_at").notNull(),
}, (table) => [
  index("agents_by_pack").on(table.rootAgentId),
  index("agents_by_spawner").on(table.spawnedBy),
  uniqueIndex("one_agent_per_session").on(table.sessionToken),
  check("agents_not_self_spawned", sql`${table.spawnedBy} IS NULL OR ${table.spawnedBy} <> ${table.id}`),
  check("agents_root_is_self", sql`${table.spawnedBy} IS NOT NULL OR ${table.rootAgentId} = ${table.id}`),
  check("agents_kind", sql`${table.kind} IN ('operator','session','agent')`),
]);

// ── facts only some agents have ──────────────────────────────────────────────

export const agentWorktrees = sqliteTable("agent_worktrees", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  path: text("path").notNull(),
  branch: text("branch").notNull(),
  base: text("base").notNull(),
  provider: text("provider", { enum: WORKTREE_PROVIDER_IDS }).notNull(),
});

/** The project directory an agent was launched for: the one directory its fleet shares, whose
 *  project settings file its worker headers and command locks read. Written at registration,
 *  so orchd knows it before the agent's first status report. */
export const agentProjects = sqliteTable("agent_projects", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  path: text("path").notNull(),
});

export const agentEndings = sqliteTable("agent_endings", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  endedAt: integer("ended_at").notNull(),
  closedBy: text("closed_by").references(() => agents.id),
});

/** IMMUTABLE provenance for an agent another host's orchd asked this one to run, and for
 *  everything that agent spawns here: the host that asked, and the agent there whose spawn
 *  started it. Neither lives in this store, so neither is a reference. No row: asked for
 *  on this host. */
export const agentOrigins = sqliteTable("agent_origins", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  askedByHostId: text("asked_by_host_id").$type<HostId>().notNull(),
  spawnerId: text("spawner_id"),
}, (table) => [index("agent_origins_by_asking_host").on(table.askedByHostId)]);

/** The agent's current state as it last reported it over the socket. One row per
 *  agent, replaced in place: a cell, not a log. History is orchd's status.jsonl.
 *  Liveness is NOT here (agent_processes); a dead process reads `exited` whatever
 *  this row says. */
export const agentStatus = sqliteTable("agent_status", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  state: text("state").notNull(),
  lastError: text("last_error"),
  modelProvider: text("model_provider"),
  modelId: text("model_id"),
  thinking: text("thinking"),
  task: text("task"),
  dispatchId: text("dispatch_id"),
  lastText: text("last_text"),
  currentFile: text("current_file"),
  filesTouched: text("files_touched"),
  tokensIn: integer("tokens_in"),
  tokensOut: integer("tokens_out"),
  cacheRead: integer("cache_read"),
  cacheWrite: integer("cache_write"),
  cost: real("cost"),
  contextTokens: integer("context_tokens"),
  contextPercent: real("context_percent"),
  turns: integer("turns"),
  sessionPath: text("session_path"),
  sessionId: text("session_id"),
  project: text("project"),
  extensionHash: text("extension_hash"),
  startedAt: integer("started_at"),
  finishedAt: integer("finished_at"),
  updatedAt: integer("updated_at").notNull(),
  blockedMessage: text("blocked_message"),
});

export const agentPlexers = sqliteTable("agent_plexers", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  plexerId: text("plexer_id").notNull().references(() => plexers.id),
});

// ── satellites: one independently-varying fact over one timeline ─────────────

/** Where every agent runs: the host, and the directory it runs in there. Every agent has
 *  exactly one open row from the moment its row is written, this machine's agents included,
 *  so no absence ever stands for a place. Host and directory change together: a session
 *  that re-registers from another host or directory closes its row and opens the next.
 *  An agent this orchd asked another host to run keeps its row here as the reference. */
export const agentHosts = sqliteTable("agent_hosts", {
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  hostId: text("host_id").$type<HostId>().notNull().references(() => hosts.id),
  cwd: text("cwd").notNull(),
}, (table) => [
  primaryKey({ columns: [table.agentId, table.since] }),
  uniqueIndex("one_agent_host").on(table.agentId).where(sql`until IS NULL`),
  index("agent_hosts_by_host").on(table.hostId).where(sql`until IS NULL`),
  check("agent_hosts_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

/** The OS process an agent runs as, on the host its open `agent_hosts` row names. */
export const agentProcesses = sqliteTable("agent_processes", {
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  pid: integer("pid").notNull(),
  startToken: text("start_token"),
}, (table) => [
  primaryKey({ columns: [table.agentId, table.since] }),
  uniqueIndex("one_live_process").on(table.agentId).where(sql`until IS NULL`),
  check("agent_processes_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

export const agentHandles = sqliteTable("agent_handles", {
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  handle: text("handle").notNull(),
}, (table) => [
  primaryKey({ columns: [table.agentId, table.since] }),
  uniqueIndex("one_handle").on(table.agentId).where(sql`until IS NULL`),
  check("agent_handles_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

export const agentSpaces = sqliteTable("agent_spaces", {
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  spaceId: text("space_id").notNull().references(() => spaces.id),
}, (table) => [
  primaryKey({ columns: [table.agentId, table.since] }),
  uniqueIndex("one_space").on(table.agentId).where(sql`until IS NULL`),
  check("agent_spaces_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

export const agentTunings = sqliteTable("agent_tunings", {
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  model: text("model").notNull(),
  thinking: text("thinking"),
}, (table) => [
  primaryKey({ columns: [table.agentId, table.since] }),
  uniqueIndex("one_tuning").on(table.agentId).where(sql`until IS NULL`),
  check("agent_tunings_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

/** A read-only agent: it keeps the tools that read, and writes only in its output directory
 *  when it has one. An agent with no row has every tool its harness gives it. Written with the
 *  spawn and never changed. */
export const agentReadOnly = sqliteTable("agent_read_only", {
  agentId: text("agent_id").primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  /** The one directory the agent may write in. NULL: it writes nothing. */
  outDir: text("out_dir"),
  setAt: integer("set_at").notNull(),
});

/** An agent launched as a worker: its session leaves out the tools that drive or watch other
 *  agents. A spawned agent that may not spawn gets a row.
 *  An agent with no row is a lead. Written with the spawn and never changed. */
export const agentWorkers = sqliteTable("agent_workers", {
  agentId: text("agent_id").primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  setAt: integer("set_at").notNull(),
});

/** The queue lane an agent drains: it takes only tasks filed under this lane. An agent with no
 *  row takes only tasks filed under no lane. Written with the spawn and never changed. */
export const agentLanes = sqliteTable("agent_lanes", {
  agentId: text("agent_id").primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  lane: text("lane").notNull(),
  setAt: integer("set_at").notNull(),
});

/** How an agent's session reports to orch and takes its deliveries: one of the integrations
 *  its harness offers, such as a mod or hooks. An agent orch did not launch has no row.
 *  Written with the spawn and never changed. */
export const agentIntegrations = sqliteTable("agent_integrations", {
  agentId: text("agent_id").primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  integration: text("integration").notNull(),
  setAt: integer("set_at").notNull(),
});

/** The form an agent's harness runs in over time: `tui`, `oneshot` or `acp`. An agent orch
 *  did not launch has no row. */
export const agentForms = sqliteTable("agent_forms", {
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  form: text("form").notNull(),
}, (table) => [
  primaryKey({ columns: [table.agentId, table.since] }),
  uniqueIndex("one_form").on(table.agentId).where(sql`until IS NULL`),
  check("agent_forms_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

export const agentLeases = sqliteTable("agent_leases", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  agentId: text("agent_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  orchId: text("orch_id").notNull().references(() => agents.id),
  since: integer("since").notNull(),
  until: integer("until"),
  releaseReason: text("release_reason"),
}, (table) => [
  uniqueIndex("one_lease").on(table.agentId).where(sql`until IS NULL`),
  index("leases_by_orch").on(table.orchId).where(sql`until IS NULL`),
  check("agent_leases_reason", sql`${table.releaseReason} IS NULL OR ${table.releaseReason} IN ('released','handoff','adopted','expired')`),
  check("agent_leases_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
  check("agent_leases_closed_has_reason", sql`(${table.until} IS NULL) = (${table.releaseReason} IS NULL)`),
  check("agent_leases_not_self", sql`${table.orchId} <> ${table.agentId}`),
]);

// ── where groupings live ─────────────────────────────────────────────────────

export const spacePlexers = sqliteTable("space_plexers", {
  spaceId: text("space_id").notNull().references(() => spaces.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  plexerId: text("plexer_id").notNull().references(() => plexers.id),
  handle: text("handle").notNull(),
}, (table) => [
  primaryKey({ columns: [table.spaceId, table.since] }),
  uniqueIndex("one_space_home").on(table.spaceId).where(sql`until IS NULL`),
  check("space_plexers_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

export const packPlexers = sqliteTable("pack_plexers", {
  packId: text("pack_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  plexerId: text("plexer_id").notNull().references(() => plexers.id),
  handle: text("handle").notNull(),
}, (table) => [
  primaryKey({ columns: [table.packId, table.since] }),
  uniqueIndex("one_pack_home").on(table.packId).where(sql`until IS NULL`),
  check("pack_plexers_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

export const packIntakes = sqliteTable("pack_intakes", {
  packId: text("pack_id").notNull().references(() => agents.id, { onDelete: "cascade" }),
  spaceId: text("space_id").notNull().references(() => spaces.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
}, (table) => [
  primaryKey({ columns: [table.packId, table.spaceId, table.since] }),
  uniqueIndex("one_intake").on(table.packId, table.spaceId).where(sql`until IS NULL`),
  check("pack_intakes_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
]);

// ── work ─────────────────────────────────────────────────────────────────────

export const tasks = sqliteTable("tasks", {
  id: text("id").notNull().primaryKey(),
  text: text("text").notNull(),
  opts: text("opts").notNull(),
  enqueuedBy: text("enqueued_by").notNull().references(() => agents.id),
  scopeAgentId: text("scope_agent_id").references(() => agents.id),
  scopePackId: text("scope_pack_id").references(() => agents.id),
  scopeSpaceId: text("scope_space_id").references(() => spaces.id),
  createdAt: integer("created_at").notNull(),
}, (table) => [
  index("tasks_by_agent").on(table.scopeAgentId),
  index("tasks_by_pack").on(table.scopePackId),
  index("tasks_by_space").on(table.scopeSpaceId),
  index("tasks_by_enqueuer").on(table.enqueuedBy),
  check(
    "tasks_exactly_one_scope",
    sql`(${table.scopeAgentId} IS NOT NULL) + (${table.scopePackId} IS NOT NULL) + (${table.scopeSpaceId} IS NOT NULL) = 1`,
  ),
]);

export const taskCancellations = sqliteTable("task_cancellations", {
  taskId: text("task_id").notNull().primaryKey().references(() => tasks.id, { onDelete: "cascade" }),
  cancelledAt: integer("cancelled_at").notNull(),
  cancelledBy: text("cancelled_by").notNull().references(() => agents.id),
});

export const taskAttempts = sqliteTable("task_attempts", {
  taskId: text("task_id").notNull().references(() => tasks.id, { onDelete: "cascade" }),
  since: integer("since").notNull(),
  until: integer("until"),
  agentId: text("agent_id").notNull().references(() => agents.id),
  dispatchId: text("dispatch_id").notNull(),
  outcome: text("outcome"),
  result: text("result"),
  error: text("error"),
}, (table) => [
  primaryKey({ columns: [table.taskId, table.since] }),
  uniqueIndex("one_open_attempt").on(table.taskId).where(sql`until IS NULL`),
  index("attempts_running").on(table.agentId).where(sql`until IS NULL`),
  check("task_attempts_outcome", sql`${table.outcome} IS NULL OR ${table.outcome} IN ('done','failed')`),
  check("task_attempts_interval", sql`${table.until} IS NULL OR ${table.until} > ${table.since}`),
  check("task_attempts_closed_has_outcome", sql`(${table.until} IS NULL) = (${table.outcome} IS NULL)`),
  check("task_attempts_failed_has_error", sql`${table.outcome} <> 'failed' OR ${table.error} IS NOT NULL`),
  check("task_attempts_result_only_done", sql`${table.outcome} = 'done' OR ${table.result} IS NULL`),
]);

// ── human consent ────────────────────────────────────────────────────────────

export const grantRequests = sqliteTable("grant_requests", {
  id: text("id").notNull().primaryKey(),
  actionHash: text("action_hash").notNull(),
  kind: text("kind").notNull(),
  requestedBy: text("requested_by").references(() => agents.id),
  requestedAt: integer("requested_at").notNull(),
}, (table) => [index("grants_by_action").on(table.actionHash)]);

export const grantRequestParams = sqliteTable("grant_request_params", {
  requestId: text("request_id").notNull().references(() => grantRequests.id, { onDelete: "cascade" }),
  name: text("name").notNull(),
  value: text("value").notNull(),
}, (table) => [primaryKey({ columns: [table.requestId, table.name] })]);

/** A challenge orchd issued for one request: the human signs its nonce and the request's action
 *  digest with orch-guard. A nonce is spent by the one approval that carries it. */
export const grantChallenges = sqliteTable("grant_challenges", {
  nonce: text("nonce").notNull().primaryKey(),
  requestId: text("request_id").notNull().references(() => grantRequests.id, { onDelete: "cascade" }),
  digest: text("digest").notNull(),
  issuedAt: integer("issued_at").notNull(),
  expiresAt: integer("expires_at").notNull(),
}, (table) => [check("grant_challenges_expiry", sql`${table.expiresAt} > ${table.issuedAt}`)]);

export const grantApprovals = sqliteTable("grant_approvals", {
  requestId: text("request_id").notNull().primaryKey().references(() => grantRequests.id, { onDelete: "cascade" }),
  approvedAt: integer("approved_at").notNull(),
  expiresAt: integer("expires_at").notNull(),
  hostId: text("host_id").$type<HostId>().notNull().references(() => hosts.id),
}, (table) => [check("grant_approvals_expiry", sql`${table.expiresAt} > ${table.approvedAt}`)]);

/** The human's signature on an approval: over the challenge nonce it spent and the action digest.
 *  A nonce is spent by one approval only; a spend re-verifies the signature. */
export const grantSignatures = sqliteTable("grant_signatures", {
  requestId: text("request_id").notNull().primaryKey().references(() => grantApprovals.requestId, { onDelete: "cascade" }),
  nonce: text("nonce").notNull().unique().references(() => grantChallenges.nonce),
  signature: text("signature").notNull(),
});

/** The human's signer on this host: the public key orch-guard enrolled. While it is here only its
 *  signature approves a grant, and changing or removing it takes a grant it signed. */
export const grantSigners = sqliteTable("grant_signers", {
  hostId: text("host_id").$type<HostId>().notNull().primaryKey().references(() => hosts.id),
  kind: text("kind").notNull(),
  keyName: text("key_name"),
  signer: text("signer"),
  algorithm: text("algorithm"),
  publicKey: text("public_key"),
  alwaysVerified: integer("always_verified"),
  chosenAt: integer("chosen_at").notNull(),
}, (table) => [
  check("grant_signers_kind", sql`${table.kind} IN ('off','tpm','pin','hello')`),
  check("grant_signers_key", sql`(${table.kind} = 'off' AND ${table.keyName} IS NULL AND ${table.signer} IS NULL AND ${table.algorithm} IS NULL AND ${table.publicKey} IS NULL AND ${table.alwaysVerified} IS NULL) OR (${table.kind} <> 'off' AND ${table.keyName} IS NOT NULL AND ${table.signer} IS NOT NULL AND ${table.algorithm} IS NOT NULL AND ${table.publicKey} IS NOT NULL AND ${table.alwaysVerified} IS NOT NULL)`),
  check("grant_signers_algorithm", sql`${table.algorithm} IN ('rsa-pkcs1-sha256','ecdsa-p256-sha256')`),
  check("grant_signers_verified", sql`${table.alwaysVerified} IN (0,1)`),
]);

export const grantDenials = sqliteTable("grant_denials", {
  requestId: text("request_id").notNull().primaryKey().references(() => grantRequests.id, { onDelete: "cascade" }),
  deniedAt: integer("denied_at").notNull(),
});

export const grantSpends = sqliteTable("grant_spends", {
  requestId: text("request_id").notNull().primaryKey().references(() => grantRequests.id, { onDelete: "cascade" }),
  spentAt: integer("spent_at").notNull(),
  spentBy: text("spent_by").references(() => agents.id),
});

// ── command locks ────────────────────────────────────────────────────────────

/** One `locked_commands` pattern held by one live `orch lock` process instance. */
export const commandLocks = sqliteTable("command_locks", {
  pattern: text("pattern").notNull().primaryKey(),
  hostId: text("host_id").$type<HostId>().notNull(),
  pid: integer("pid").notNull(),
  startToken: text("start_token"),
  agentId: text("agent_id").references(() => agents.id, { onDelete: "cascade" }),
  command: text("command").notNull(),
  acquiredAt: integer("acquired_at").notNull(),
});

// ── councils ─────────────────────────────────────────────────────────────────

/** A council: agents on different models that review one subject and score it, round by round. */
export const councils = sqliteTable("councils", {
  id: text("id").notNull().primaryKey(),
  name: text("name").notNull(),
  /** The council's own directory. Each member writes in a directory under it, named for the member. */
  directory: text("directory").notNull(),
  /** The agent that convened it, and does the work between rounds. */
  convenedBy: text("convened_by").notNull().references(() => agents.id),
  /** Every score is a whole number from 0 to this. Fixed when the council is convened. */
  scale: integer("scale").notNull(),
  convenedAt: integer("convened_at").notNull(),
  /** NULL: the council is still open. */
  closedAt: integer("closed_at"),
}, (table) => [uniqueIndex("one_council_per_directory").on(table.directory)]);

/** The agents that sit on a council. `name` is the name a member sits under: it names the
 *  member's directory and its reviews, and stays when the agent is renamed. An agent sits on
 *  one council. */
export const councilMembers = sqliteTable("council_members", {
  agentId: text("agent_id").notNull().primaryKey().references(() => agents.id, { onDelete: "cascade" }),
  councilId: text("council_id").notNull().references(() => councils.id, { onDelete: "cascade" }),
  name: text("name").notNull(),
}, (table) => [uniqueIndex("one_member_per_name").on(table.councilId, table.name)]);

/** One member's review of one round. The row is written when the round's prompt is dispatched,
 *  and scored once, when that run finishes. Like a run, it outlives the member's agent. */
export const councilReviews = sqliteTable("council_reviews", {
  dispatchId: text("dispatch_id").notNull().primaryKey(),
  councilId: text("council_id").notNull().references(() => councils.id, { onDelete: "cascade" }),
  round: integer("round").notNull(),
  /** The member's name when the round was asked for. */
  member: text("member").notNull(),
  askedAt: integer("asked_at").notNull(),
  /** The score in the member's round file. NULL until the run finishes, and when the file carries none. */
  score: integer("score"),
  /** What is wrong with the round file, when orch could read no score from it. */
  problem: text("problem"),
  /** NULL: the run has not finished. */
  scoredAt: integer("scored_at"),
}, (table) => [uniqueIndex("one_review_per_round").on(table.councilId, table.round, table.member)]);

// ── derived states ───────────────────────────────────────────────────────────

/** Every agent whose ending row is absent — the only definition of "still
 *  running" this schema has. Both scope checks below are the same question
 *  asked of a different set of agents. */
function stillRunning(agentId: AnySQLiteColumn): SQL {
  return notExists(new QueryBuilder().select({ one: sql`1` }).from(agentEndings).where(eq(agentEndings.agentId, agentId)));
}

/**
 * The state of a task, read off the rows that record what happened to it.
 *
 * Cancellation wins over everything. A task whose scope has no agent left alive
 * is unrunnable rather than queued: nothing can ever claim it, and saying so is
 * the difference between a queue that drains and one that looks busy forever.
 */
export const taskStates = sqliteView("task_states").as((qb) => {
  const attempt = alias(taskAttempts, "attempt");
  const latest = alias(taskAttempts, "latest");
  const packed = alias(agents, "packed");
  const intaken = alias(agents, "intaken");

  const unclaimable = or(isNull(attempt.taskId), isNull(attempt.until), eq(attempt.outcome, "failed"));
  const scopeIsGone = or(
    and(isNotNull(tasks.scopeAgentId), exists(
      new QueryBuilder().select({ one: sql`1` }).from(agentEndings).where(eq(agentEndings.agentId, tasks.scopeAgentId)),
    )),
    and(isNotNull(tasks.scopePackId), notExists(
      new QueryBuilder().select({ one: sql`1` }).from(packed)
        .where(and(eq(packed.rootAgentId, tasks.scopePackId), stillRunning(packed.id))),
    )),
    and(isNotNull(tasks.scopeSpaceId), notExists(
      new QueryBuilder().select({ one: sql`1` }).from(intaken)
        .innerJoin(packIntakes, and(
          eq(packIntakes.packId, intaken.rootAgentId),
          eq(packIntakes.spaceId, tasks.scopeSpaceId),
          isNull(packIntakes.until),
        ))
        .where(stillRunning(intaken.id)),
    )),
  );

  return qb.select({
    // Named for what it identifies, not for the column it came from: the view's
    // own name for its key is `task_id`, as every other table spells it.
    taskId: sql<string>`${tasks.id}`.as("task_id"),
    state: sql<string>`CASE
      WHEN ${taskCancellations.taskId} IS NOT NULL THEN 'cancelled'
      WHEN ${unclaimable} AND ${scopeIsGone} THEN 'unrunnable'
      WHEN ${attempt.taskId} IS NULL THEN 'queued'
      WHEN ${attempt.until} IS NULL THEN 'claimed'
      ELSE ${attempt.outcome}
    END`.as("state"),
  })
    .from(tasks)
    .leftJoin(taskCancellations, eq(taskCancellations.taskId, tasks.id))
    .leftJoin(attempt, and(
      eq(attempt.taskId, tasks.id),
      eq(attempt.since, sql`(SELECT MAX(${latest.since}) FROM ${taskAttempts} ${latest} WHERE ${latest.taskId} = ${tasks.id})`),
    ));
});

/** The state of a grant request, read off the approval, denial and spend rows.
 *  Expiry is absent on purpose: it depends on the clock, and a view that reads
 *  the clock answers differently for unchanged rows. Callers compare
 *  `expires_at` themselves at the instant they spend. */
export const grantStates = sqliteView("grant_states").as((qb) => qb.select({
  requestId: sql<string>`${grantRequests.id}`.as("request_id"),
  actionHash: grantRequests.actionHash,
  kind: grantRequests.kind,
  requestedAt: grantRequests.requestedAt,
  expiresAt: grantApprovals.expiresAt,
  state: sql<string>`CASE
    WHEN ${grantSpends.requestId} IS NOT NULL THEN 'spent'
    WHEN ${grantDenials.requestId} IS NOT NULL THEN 'denied'
    WHEN ${grantApprovals.requestId} IS NULL THEN 'pending'
    ELSE 'approved'
  END`.as("state"),
})
  .from(grantRequests)
  .leftJoin(grantApprovals, eq(grantApprovals.requestId, grantRequests.id))
  .leftJoin(grantDenials, eq(grantDenials.requestId, grantRequests.id))
  .leftJoin(grantSpends, eq(grantSpends.requestId, grantRequests.id)));

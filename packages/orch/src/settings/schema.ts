import * as path from "node:path";
import { z } from "zod";
import { FORM_IDS } from "../types/form.ts";
import { ADAPTER_IDS } from "../types/adapter.ts";
import { BACKEND_IDS, PLEXER_IDS, TILE_FIRST_SPLITS } from "../types/backend.ts";
import { COUNCIL_CONTEXTS, COUNCIL_STOPS } from "../types/council.ts";
import { THINKING_LEVELS } from "../types/policy.ts";
import { WORKTREE_PROVIDER_IDS } from "../types/worktree.ts";
import { ORCH_RUNTIMES } from "../runtimes.ts";
import { FIXED_PATH_MESSAGE, hasFixedPath } from "../policy/command-paths.ts";
import { COMMAND_PATTERN_MESSAGE, isCommandPattern } from "../policy/command-gate.ts";
import { ROLES } from "../types/policy.ts";
import { HOST_SHELLS } from "../types/host.ts";
import { MAIL_DELIVERIES, UPDATE_CHANNELS, NOTIFICATION_POSITIONS, NOTIFY_STATES, type NotifyState } from "../types/settings.ts";
import type { OrchDir } from "../types/core.ts";
import { DETACH_KEY_PATTERN } from "../cli/detach-key.ts";
import { isNameUnderAny } from "../text.ts";

/** The one settings.json schema version. Pre-publish there is no legacy support:
 * exactly ONE live schema, no reader accepts two, and a file with any other version is
 * invalid and recreated by `orch setup`. This stamp is 1 and DOES NOT MOVE (CLAUDE.md
 * Rule 14): nothing has published, so there is no installed base to version against.
 * On a shape change, fix every writer/reader/test — never the number. */
export const SETTINGS_SCHEMA = 1;
/** The root key that names a settings file's shape: the file's, never a setting, and written by orchd. */
export const SCHEMA_VERSION_KEY = "schemaVersion";

const PositiveInt = z.number().int().positive();
const SettingsCommand = z.string().refine((command) => !hasFixedPath(command), FIXED_PATH_MESSAGE);
const CommandPattern = SettingsCommand.refine(isCommandPattern, COMMAND_PATTERN_MESSAGE);

/** Compaction point in tokens, by harness, then by that harness's model spec. */
export const CompactionTableSchema = z.partialRecord(z.enum(ADAPTER_IDS), z.record(z.string().min(1), PositiveInt));

export const HostSchema = z.strictObject({
  /** Where ssh connects: user@host, the host an IP, a tailnet name, or any name DNS resolves.
   *  orch reads no ~/.ssh/config, so an alias from one names nothing here. */
  dest: z.string().min(1),
  port: PositiveInt.optional(),
  /** Where orch is installed there: posix unless the host runs Windows, then wsl or windows. */
  shell: z.enum(HOST_SHELLS).optional(),
  /** ORCH_DIR on that host, when it is not the default there. */
  orch_dir: z.string().min(1).optional(),
});

/** The states a notify entry delivers on when it declares no `on` list of its own:
 *  work needs you, work broke, work finished. A notifier silent on `done` never
 *  tells you the thing you were waiting for. */
export const NOTIFY_DEFAULT_ON: readonly NotifyState[] = ["blocked", "error", "done"];
/** The states `orch monitor` shows: work needs you, work waits on a lock, work broke,
 *  work finished, work died. Every mid-turn flip (working, idle, unknown) stays on `orch events`. */
export const MONITOR_DEFAULT_ON: readonly NotifyState[] = ["asking", "waiting", "blocked", "done", "error", "aborted", "exited"];
const NotifyOnSchema = z.array(z.enum(NOTIFY_STATES)).optional();
export const NotifyEntrySchema = z.discriminatedUnion("id", [
  z.strictObject({ id: z.literal("desktop"), on: NotifyOnSchema }),
  z.strictObject({
    id: z.literal("webhook"),
    on: NotifyOnSchema,
    url: z.string().min(1).refine((value) => {
      try {
        const protocol = new URL(value).protocol;
        return protocol === "http:" || protocol === "https:";
      } catch {
        return false;
      }
    }, "must be an http or https URL"),
  }),
  z.strictObject({
    id: z.literal("command"),
    on: NotifyOnSchema,
    command: z.union([
      z.string().min(1),
      z.tuple([z.string().min(1)], z.string()),
    ]),
  }),
  z.strictObject({ id: z.literal("sound"), on: NotifyOnSchema }),
  ...PLEXER_IDS.map((id) => z.strictObject({ id: z.literal(id), on: NotifyOnSchema })),
]);

/** Every sink id, read off the schema so nothing re-lists the union. A sink named
 *  for a plexer must not put that plexer's name in core (Rule 10). */
export const NOTIFY_IDS: readonly string[] = NotifyEntrySchema.options.map((option) => option.shape.id.value);

/** The one field a sink carries beyond its id and states, keyed by sink id. Read off the
 *  schema, so a new sink is offered everywhere without a second list to keep in step. */
export const NOTIFY_SINK_FIELD: Readonly<Record<string, string>> = Object.fromEntries(
  NotifyEntrySchema.options.flatMap((option) => {
    const field = Object.keys(option.shape).find((key) => key !== "id" && key !== "on");
    return field === undefined ? [] : [[option.shape.id.value, field]];
  }),
);

/** The sinks whose whole entry is an id and its states - nothing to type, so a plain checkbox. */
export const NOTIFY_SIMPLE_IDS: readonly string[] = NOTIFY_IDS.filter((id) => NOTIFY_SINK_FIELD[id] === undefined);

export const SETTINGS_DEFAULTS = {
  fleet: { max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false, orch_peers: false },
  mail: { to_spawner: "prompt-unless-focused", to_worker: "prompt", to_orch: "prompt-unless-focused" },
  queue: { max_retries: 1, dispatch_concurrency: 4 },
  retention: { ended_agents_days: 90, ended_agent_rows_ms: 3_600_000, queue_days: 14, events_days: 7, runs_days: 30, outbox_days: 7, control_outcomes_days: 30, logs_days: 7, sweep_interval_ms: 3_600_000 },
  lock: { retries: 50, interval_ms: 100, stale_ms: 10_000 },
  questions: { renag_ms: 120_000, renag_limit: 5 },
  monitor: { on: MONITOR_DEFAULT_ON, summary_chars: 400 },
  monitor_tool: { batch_ms: 200, max_events_per_minute: 120, tail_lines: 500 },
  notification: { position: "top-left", title_chars: 60 },
  locked_commands: { commands: [], applies_to: ROLES },
  denied_commands: { commands: [], applies_to: ROLES.filter((role) => role !== "orch") },
  gated_commands: [],
  settings_file: { typo_max_edits: 2 },
  project: { file: ".orch/settings.json" },
  logging: { level: "info", slow_tool_ms: 1_000, stall_ms: 500, stall_poll_ms: 1_000 },
  timeouts: { dispatch_ack_ms: 10_000, wait_ms: 300_000, adapter_command_ms: 60_000, notify_ms: 3_000, spawn_attach_ms: 60_000, spawn_attach_poll_ms: 500, lock_wait_ms: 180_000, lock_poll_ms: 1_000, reset_ready_ms: 75_000, reset_poll_ms: 250, daemon_probe_ms: 10_000, acp_probe_ms: 5_000, server_ready_ms: 30_000, session_close_ms: 2_000, abort_gap_ms: 500, machine_ms: 600_000 },
  servers: { idle_ms: 30_000, silence_ms: 45_000, reconnect_ms: 1_000, backfill_messages: 50 },
  defaults: { worktree: false, thinking: "medium", thinking_by_harness: {}, forms: {}, extensions: {} },
  daemon: { tcp_port: 3716, outbox_drain_ms: 1_000, work_tick_ms: 5_000, liveness_poll_ms: 5_000, bridge_reconnect_ms: 1_000, outbox_max_attempts: 120, report_timeout_ms: 500, request_timeout_ms: 5_000, subscriber_queue_bytes: 8_388_608, harness_event_batch_ms: 1_000, harness_event_chars: 200 },
  doctor: { unclaimed_after_ms: 120_000 },
  grants: { key_name: "garm", challenge_ttl_ms: 120_000, call_timeout_ms: 10_000, approval_ttl_ms: 600_000 },
  update: { check: true, channel: "beta", registry_url: "https://registry.npmjs.org", fetch_timeout_ms: 10_000, install_command: ["npm", "install", "-g"], install_timeout_ms: 300_000 },
  pty: { scrollback_lines: 10_000, cols: 120, rows: 40, term: "xterm-256color" },
  attach: { queue_bytes: 1_048_576, detach_key: "ctrl-]" },
  links: { ssh_command: "ssh", ssh_keygen_command: "ssh-keygen", ssh_keyscan_command: "ssh-keyscan", connect_timeout_s: 10, keepalive_interval_s: 15, keepalive_count: 3, request_timeout_ms: 10_000, deliver_timeout_ms: 60_000, receipt_ttl_ms: 600_000, ping_interval_ms: 5_000, silence_timeout_ms: 15_000, retry_after_loss_ms: 250, retry_reset_after_ms: 30_000, retry_floor_ms: 1_000, retry_cap_ms: 300_000, resume_max_age_ms: 43_200_000 },
  workers: { inherit_mcp: false, inherit_skills: false, builtin_tools: true, compact_at_tokens: {} },
  orchs: { append_system_prompt: "APPEND_SYSTEM.md" },
  // What a registered caller (an agent or a harness session) may write with `orch settings`:
  // the project's own commands, which the orchestrator knows and the human need not type.
  agents: { env: { GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0" }, writable_settings: ["workers.verify_commands", "locked_commands.commands"] },
  tiling: { first_split: "rows" },
  worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300_000 },
  counts: { tail: 20, peek: 25 },
  council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
  // `.agents/skills` is the cross-harness standard, so the real files live there once; setup links it into each enabled harness's own skills directory.
  skills: { install: true, store: "~/.agents/skills", link: [] },
} as const;

/** Where a project's settings file sits, relative to the project directory. */
const ProjectFile = z.string().min(1).refine(
  (value) => !path.isAbsolute(value) && !value.split(/[\\/]/).includes(".."),
  "must be a relative path with no .. segment",
);

const FLEET_SCHEMA = z.strictObject({
  max_agents_per_pack: PositiveInt.optional(),
  /** Most agents one tab holds. A tab is orch's word for a plexer group; the
   *  count is the group's placements, read through the layout capability. */
  max_agents_per_tab: PositiveInt.optional(),
  /** How deep a provenance tree may grow by spawning: 1 = only a root may spawn
   *  (a slave calling `orch spawn` is refused); N lets an agent at depth < N spawn.
   */
  max_depth: PositiveInt.optional(),
  max_agents_total: PositiveInt.optional(),
  max_agents_per_space: z.record(z.string(), PositiveInt).optional(),
  /** A spawn is refused while the machine has less memory than this available, in MiB. */
  min_free_memory_mb: PositiveInt.optional(),
  worker_peer_tools: z.boolean().optional(),
  cross_space: z.boolean().optional(),
  /** Leading orchs may see each other with `orch orchs` and talk with `orch message`. */
  orch_peers: z.boolean().optional(),
});

/** The full contract for `$ORCH_DIR/settings.json` — user-editable, whole-file
 * JSON round-trip, schemaVersion-stamped, validated loudly on every load. */
export const SETTINGS_FILE_SCHEMA = z.strictObject({
  schemaVersion: z.literal(SETTINGS_SCHEMA),
  /** The JS runtime this install executes under — a REQUIRED top-level scalar, chosen at
   * `orch setup`. Not a member of `defaults` (no spawn may pick its own runtime) and not
   * an `enabled` set (exactly one runtime executes an install). Never defaulted on read. */
  runtime: z.enum(ORCH_RUNTIMES),
  /** Providers whose integrations setup enabled; any of them can be spawned. */
  enabled: z.strictObject({
    adapters: z.array(z.enum(ADAPTER_IDS)),
    backends: z.array(z.enum(BACKEND_IDS)),
  }).optional(),
  defaults: z.strictObject({
    adapter: z.enum(ADAPTER_IDS).optional(),
    backend: z.enum(BACKEND_IDS).optional(),
    /** One model per harness: each names models in its own vocabulary, so a single
     *  string can only ever be launchable by one of them. */
    models: z.partialRecord(z.enum(ADAPTER_IDS), z.string()).optional(),
    thinking: z.enum(THINKING_LEVELS).optional(),
    thinking_by_harness: z.partialRecord(z.enum(ADAPTER_IDS), z.enum(THINKING_LEVELS)).optional(),
    forms: z.partialRecord(z.enum(ADAPTER_IDS), z.enum(FORM_IDS)).optional(),
    /** The extension each harness's sessions run; a spawn refuses one the harness does not offer. */
    extensions: z.partialRecord(z.enum(ADAPTER_IDS), z.string()).optional(),
    worktree: z.boolean().optional(),
  }).optional(),
  fleet: FLEET_SCHEMA.optional(),
  /** Mail is what one agent sends another. Each direction picks its own landing:
   * `prompt` types the text into the recipient's input as it arrives, whoever is in
   * the pane; `prompt-unless-focused` does the same unless the human is in that pane,
   * when it publishes instead; `events` always publishes it as a `message` event the
   * recipient reads from `orch events`, so the input is never touched. `to_spawner`
   * governs mail a worker sends the agent that spawned it; `to_orch` mail between two
   * leading orchs; `to_worker` every other mail. */
  mail: z.strictObject({
    to_spawner: z.enum(MAIL_DELIVERIES).optional(),
    to_worker: z.enum(MAIL_DELIVERIES).optional(),
    to_orch: z.enum(MAIL_DELIVERIES).optional(),
  }).optional(),
  models: z.strictObject({
    /** The launch gate PER HARNESS: a spawn is refused unless its model matches one of
     *  these patterns. A pattern is written in that harness's own vocabulary, so one
     *  shared list could only ever restrict one of them. Empty allows every offered model. */
    allowed: z.partialRecord(z.enum(ADAPTER_IDS), z.array(z.string())).optional(),
    /** The quicklist PER HARNESS, passed to that harness's native cycle/picker and nothing
     *  else. It never gates a launch: a model outside it stays launchable. Empty passes none. */
    preferred: z.partialRecord(z.enum(ADAPTER_IDS), z.array(z.string())).optional(),
  }).optional(),
  /** What a spawned worker may use. Its extensions and plugins are the user's harness setup, untouched. */
  workers: z.strictObject({
    /** Load the user's MCP servers. Off saves the tokens their tool definitions cost each turn. */
    inherit_mcp: z.boolean().optional(),
    /** Load the user's skills. Off saves the tokens their list costs each turn. */
    inherit_skills: z.boolean().optional(),
    builtin_tools: z.boolean().optional(),
    allow_tools: z.array(z.string()).optional(),
    /** Commands a worker runs to verify its own slice, named in its header. */
    verify_commands: z.array(SettingsCommand).optional(),
    /** The context size, in tokens, at which a worker compacts, by harness, then by model spec.
     *  A pair with no entry keeps the harness's own default. */
    compact_at_tokens: CompactionTableSchema.optional(),
  }).optional(),
  /** What every agent orch gives a task gets, on every harness. */
  orchs: z.strictObject({
    /** The file whose text goes in the header of each task. A relative path resolves
     *  against the directory of the settings file that names it. */
    append_system_prompt: z.string().min(1).optional(),
  }).optional(),
  /** What a registered caller may change about this install. The human may change anything. */
  agents: z.strictObject({
    env: z.record(z.string(), z.string()).optional(),
    /** Registry keys an agent or a harness session may write with `orch settings`.
     *  The registry writer refuses a key it does not declare, and this key itself. */
    writable_settings: z.array(z.string()).optional(),
  }).optional(),
  queue: z.strictObject({
    max_retries: z.number().int().nonnegative().optional(),
    dispatch_concurrency: PositiveInt.optional(),
  }).optional(),
  /** Retention windows in days for ended agents, settled queue tasks, stored events,
   * completed runs, delivered outbox messages, and logs. */
  logging: z.strictObject({
    level: z.enum(["error", "warn", "info", "debug", "trace"]).optional(),
    slow_tool_ms: PositiveInt.optional(),
    stall_ms: PositiveInt.optional(),
    stall_poll_ms: PositiveInt.optional(),
  }).optional(),
  retention: z.strictObject({
    /** JSONL history of gone agents older than this many days; null keeps it forever. */
    ended_agents_days: PositiveInt.nullable().optional(),
    /** How long a gone agent's store rows stay after it ends, in milliseconds. */
    ended_agent_rows_ms: PositiveInt.optional(),
    /** Settled queue tasks older than this many days. */
    queue_days: PositiveInt.optional(),
    /** Stored events older than this many days. */
    events_days: PositiveInt.optional(),
    /** Completed runs older than this many days. */
    runs_days: PositiveInt.optional(),
    /** Delivered outbox messages older than this many days. */
    outbox_days: PositiveInt.optional(),
    /** Recorded control outcomes older than this many days. */
    control_outcomes_days: PositiveInt.optional(),
    /** Headless log files older than this many days. */
    logs_days: PositiveInt.optional(),
    /** How often the daemon sweeps retained rows, in milliseconds. */
    sweep_interval_ms: PositiveInt.optional(),
  }).optional(),
  lock: z.strictObject({
    retries: PositiveInt.optional(),
    interval_ms: PositiveInt.optional(),
    stale_ms: PositiveInt.optional(),
  }).optional(),
  questions: z.strictObject({
    /** How long an unanswered question waits before the daemon asks again, in milliseconds. */
    renag_ms: PositiveInt.optional(),
    /** How many asking events the daemon emits before giving up. */
    renag_limit: PositiveInt.optional(),
  }).optional(),
  monitor: z.strictObject({
    /** The agent states `orch monitor` shows; a worker's message always shows. */
    on: NotifyOnSchema,
    /** Characters of an agent's report an `orch monitor` or `orch events` line keeps. */
    summary_chars: PositiveInt.optional(),
  }).optional(),
  /** The monitor tool a harness gets from orch's extension: a watch on any command's output. */
  monitor_tool: z.strictObject({
    batch_ms: PositiveInt.optional(),
    max_events_per_minute: PositiveInt.optional(),
    tail_lines: PositiveInt.optional(),
  }).optional(),
  timeouts: z.strictObject({
    dispatch_ack_ms: PositiveInt.optional(),
    wait_ms: PositiveInt.optional(),
    adapter_command_ms: PositiveInt.optional(),
    notify_ms: PositiveInt.optional(),
    spawn_attach_ms: PositiveInt.optional(),
    spawn_attach_poll_ms: PositiveInt.optional(),
    lock_wait_ms: PositiveInt.optional(),
    lock_poll_ms: PositiveInt.optional(),
    reset_ready_ms: PositiveInt.optional(),
    reset_poll_ms: PositiveInt.optional(),
    daemon_probe_ms: PositiveInt.optional(),
    acp_probe_ms: PositiveInt.optional(),
    server_ready_ms: PositiveInt.optional(),
    session_close_ms: PositiveInt.optional(),
    abort_gap_ms: PositiveInt.optional(),
    machine_ms: PositiveInt.optional(),
  }).optional(),
  servers: z.strictObject({
    idle_ms: PositiveInt.optional(),
    silence_ms: PositiveInt.optional(),
    reconnect_ms: PositiveInt.optional(),
    backfill_messages: PositiveInt.optional(),
  }).optional(),
  notify: z.array(NotifyEntrySchema).optional(),
  notification: z.strictObject({
    position: z.enum(NOTIFICATION_POSITIONS).optional(),
    title_chars: PositiveInt.optional(),
  }).optional(),
  locked_commands: z.strictObject({
    commands: z.array(CommandPattern).optional(),
    applies_to: z.array(z.enum(ROLES)).optional(),
  }).optional(),
  gated_commands: z.array(CommandPattern).optional(),
  denied_commands: z.strictObject({
    commands: z.array(CommandPattern).optional(),
    applies_to: z.array(z.enum(ROLES)).optional(),
  }).optional(),
  settings_file: z.strictObject({
    /** An unknown key this many edits from a declared key is a typo and is refused. */
    typo_max_edits: z.number().int().min(0).optional(),
  }).optional(),
  /** Where a project keeps its own settings, relative to its directory. */
  project: z.strictObject({
    file: ProjectFile.optional(),
  }).optional(),
  hosts: z.record(z.string(), HostSchema).optional(),
  /** The SSH link orchd holds to each host in `hosts`. */
  links: z.strictObject({
    ssh_command: z.string().min(1).optional(),
    ssh_keygen_command: z.string().min(1).optional(),
    ssh_keyscan_command: z.string().min(1).optional(),
    connect_timeout_s: PositiveInt.optional(),
    keepalive_interval_s: PositiveInt.optional(),
    keepalive_count: PositiveInt.optional(),
    request_timeout_ms: PositiveInt.optional(),
    deliver_timeout_ms: PositiveInt.optional(),
    receipt_ttl_ms: PositiveInt.optional(),
    ping_interval_ms: PositiveInt.optional(),
    silence_timeout_ms: PositiveInt.optional(),
    retry_after_loss_ms: PositiveInt.optional(),
    retry_reset_after_ms: PositiveInt.optional(),
    retry_floor_ms: PositiveInt.optional(),
    retry_cap_ms: PositiveInt.optional(),
    resume_max_age_ms: PositiveInt.optional(),
  }).optional(),
  spaces: z.record(z.string(), z.string()).optional(),
  daemon: z.strictObject({
    tcp_port: PositiveInt.optional(),
    /** How often orchd retries queued writes and consumes acknowledgements. */
    outbox_drain_ms: PositiveInt.optional(),
    work_tick_ms: PositiveInt.optional(),
    liveness_poll_ms: PositiveInt.optional(),
    bridge_reconnect_ms: PositiveInt.optional(),
    outbox_max_attempts: PositiveInt.optional(),
    report_timeout_ms: PositiveInt.optional(),
    request_timeout_ms: PositiveInt.optional(),
    subscriber_queue_bytes: PositiveInt.optional(),
    /** How long a harness's extension gathers its session's events before it reports them. */
    harness_event_batch_ms: PositiveInt.optional(),
    /** How much of one harness event's summary orchd keeps. */
    harness_event_chars: PositiveInt.optional(),
  }).optional(),
  /** The PTY orchd holds for each agent it runs as an interactive session. */
  pty: z.strictObject({
    /** Lines of scrollback each held screen keeps, and a snapshot carries. */
    scrollback_lines: PositiveInt.optional(),
    cols: PositiveInt.optional(),
    rows: PositiveInt.optional(),
    term: z.string().min(1).optional(),
  }).optional(),
  /** `orch attach`: how much output waits for a slow viewer, and the key that detaches. */
  attach: z.strictObject({
    /** Output queued for one viewer past this many bytes is dropped for a fresh snapshot. */
    queue_bytes: PositiveInt.optional(),
    detach_key: z.string().regex(DETACH_KEY_PATTERN, "must be ctrl- and one of a-z @ [ \\ ] ^ _").optional(),
  }).optional(),
  doctor: z.strictObject({
    /** Milliseconds an agent may remain unclaimed after spawn before doctor reports it. */
    unclaimed_after_ms: PositiveInt.optional(),
  }).optional(),
  /** How a human approves a grant: with a signature garm checks, when required. */
  grants: z.strictObject({
    key_name: z.string().min(1).optional(),
    challenge_ttl_ms: PositiveInt.optional(),
    call_timeout_ms: PositiveInt.optional(),
    approval_ttl_ms: PositiveInt.optional(),
  }).optional(),
  /** Releases: which channel orch follows, where it looks, and how orch update installs one. */
  update: z.strictObject({
    check: z.boolean().optional(),
    channel: z.enum(UPDATE_CHANNELS).optional(),
    registry_url: z.string().url().optional(),
    fetch_timeout_ms: PositiveInt.optional(),
    install_command: z.array(z.string().min(1)).min(1).optional(),
    install_timeout_ms: PositiveInt.optional(),
  }).optional(),
  /** How a tab lays its agents out. `first_split` runs the tab's opening split;
   * every split after it halves the biggest pane's longer side regardless. */
  tiling: z.strictObject({
    first_split: z.enum(TILE_FIRST_SPLITS).optional(),
  }).optional(),
  /** How an agent's worktree is made. `defaults.worktree` says whether a launch wants one. */
  worktrees: z.strictObject({
    provider: z.enum(WORKTREE_PROVIDER_IDS).optional(),
    branch_prefix: z.string().min(1).optional(),
    directory: z.string().min(1).optional(),
    worktrunk_commands: z.array(z.string().min(1)).min(1).optional(),
    copy_ignored: z.boolean().optional(),
    timeout_ms: PositiveInt.optional(),
  }).optional(),
  /** What `-n <count>` shows when a command is given none. */
  counts: z.strictObject({
    tail: PositiveInt.optional(),
    peek: PositiveInt.optional(),
  }).optional(),
  /** Where a council keeps its files, what its members score out of, when it stops, whether
   *  a member keeps its conversation between rounds, and who sits on one. `stop` picks the
   *  rule: `rounds` runs that count; `score` runs until a round's mean reaches `target_score`,
   *  or fails to rise for `patience` + 1 rounds in a row. */
  council: z.strictObject({
    directory: z.string().min(1).optional(),
    scale: PositiveInt.optional(),
    stop: z.enum(COUNCIL_STOPS).optional(),
    rounds: PositiveInt.optional(),
    target_score: z.number().min(1).optional(),
    patience: z.number().int().nonnegative().optional(),
    context: z.enum(COUNCIL_CONTEXTS).optional(),
    /** The standing lineup PER HARNESS: one member per model, in that harness's own
     *  vocabulary. Every model must pass that harness's `models.allowed`. */
    models: z.partialRecord(z.enum(ADAPTER_IDS), z.array(z.string().min(1))).optional(),
  }).optional(),
  /** Whether orch may install its packaged skills, the one store holding the real files,
   * and the harness directories linked into it. Setup asks before the first install and
   * records the answer; a user who wants to manage the files themselves turns `install`
   * off and orch never writes them again. */
  skills: z.strictObject({
    install: z.boolean().optional(),
    store: z.string().min(1).optional(),
    link: z.array(z.string().min(1)).optional(),
  }).optional(),
});

export type SettingsFile = z.infer<typeof SETTINGS_FILE_SCHEMA>;

/** The sections that describe the machine, the install or orchd itself. One orchd reads them
 *  for every project at once, so a project value could not mean anything. */
const INSTALL_ONLY_SECTIONS = {
  runtime: true, enabled: true, skills: true, project: true, settings_file: true,
  daemon: true, links: true, hosts: true, servers: true, lock: true, retention: true,
  logging: true, doctor: true, grants: true, update: true, timeouts: true, queue: true,
  pty: true, attach: true, notify: true, notification: true, monitor: true, monitor_tool: true,
  counts: true, tiling: true,
  spaces: true, mail: true, questions: true,
  // The guard sections (policy/agent-settings.ts GUARD_SECTIONS, but for grants and update above): a project
  // file sits in the repo, where agents edit files, so it never holds what guards them.
  gated_commands: true, denied_commands: true, agents: true,
} as const;

/** The fleet caps that span projects. The rest of `fleet` is a project's. */
const INSTALL_ONLY_FLEET = {
  max_agents_total: true, max_agents_per_space: true, min_free_memory_mb: true, cross_space: true, orch_peers: true,
} as const;

export type InstallOnlySection = keyof typeof INSTALL_ONLY_SECTIONS;
export type InstallOnlyFleetKey = keyof typeof INSTALL_ONLY_FLEET;

/** The one list of install-only settings: a section, or one key of `fleet`. A key under one
 *  of these is install-only too. */
export const INSTALL_ONLY_KEYS: readonly string[] = [
  ...Object.keys(INSTALL_ONLY_SECTIONS),
  ...Object.keys(INSTALL_ONLY_FLEET).map((key) => `fleet.${key}`),
];

/** True when `key`, a dotted settings path, may live only in the install file. */
export function isInstallOnlyKey(key: string): boolean {
  return isNameUnderAny(key, INSTALL_ONLY_KEYS, ".");
}

/** A project file: the install file's schema without its install-only keys, every key
 *  optional. Strict at each level, so an install-only key fails by name. */
export const PROJECT_SETTINGS_FILE_SCHEMA = SETTINGS_FILE_SCHEMA.omit(INSTALL_ONLY_SECTIONS).extend({
  schemaVersion: z.literal(SETTINGS_SCHEMA).optional(),
  fleet: FLEET_SCHEMA.omit(INSTALL_ONLY_FLEET).optional(),
});

export type ProjectSettingsFile = z.infer<typeof PROJECT_SETTINGS_FILE_SCHEMA>;

/** The settings filename, as a directory watcher sees it. */
const SETTINGS_FILE = "settings.json";

/** The path of an orch dir's settings.json. Branded so a bare directory, or any other
 *  string, cannot be handed to code that expects the file. Minted in this file and nowhere else: `settingsPath` for the
 *  install file, `projectSettingsPath` for a project's, `reportedSettingsPath` for one an orchd named. */
export type SettingsFilePath = string & { readonly __brand: "SettingsFilePath" };

/** User-editable composition storage: `$orchDir/settings.json`. The one place the brand
 *  is applied: the value is built from the constant right here, so the cast asserts
 *  nothing the line above it did not just establish. */
export function settingsPath(orchDir: OrchDir): SettingsFilePath {
  return path.join(orchDir, SETTINGS_FILE) as SettingsFilePath;
}

/** A project's settings file, as `projectFilePath` resolved it. The brand's other mint. */
export function projectSettingsPath(file: string): SettingsFilePath {
  return file as SettingsFilePath;
}

/** A settings file as the orchd that owns it named it in its answer, which may be another host's. */
export function reportedSettingsPath(file: string): SettingsFilePath {
  return file as SettingsFilePath;
}

export function settingsTemporaryPath(file: string): string {
  return `${file}.${process.pid}.tmp`;
}

/**
 * True when `filename` names settings.json or the temp file its write renames on.
 *
 * A directory watcher must accept both. The write lands as create+rename, and
 * which of the two names the platform reports is not guaranteed — a watcher
 * matching only `settings.json` can miss the write outright, and this watcher
 * has no poll to fall back on. The convention lives beside the writer that mints
 * it so the two cannot drift.
 */
export function namesSettingsFile(filename: string | Buffer | null | undefined): boolean {
  const name = filename?.toString();
  if (name === undefined) return false;
  return name === SETTINGS_FILE || (name.startsWith(`${SETTINGS_FILE}.`) && name.endsWith(".tmp"));
}

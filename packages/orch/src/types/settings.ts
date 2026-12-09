import type { z } from "zod";
// Type-only: `z.infer` over the runtime schemas, erased at compile time, so
// this creates no runtime edge out of the types layer.
import type { InstallOnlyFleetKey, InstallOnlySection, NotifyEntrySchema } from "../settings/schema.ts";
import type { HOST_SETTINGS } from "./host.ts";
import type { FormId } from "./form.ts";
import type { AdapterId } from "./adapter.ts";
import { AGENT_STATES } from "../agent-state.ts";
import type { BackendId } from "./backend.ts";
import type { CouncilContext, CouncilStopMode } from "./council.ts";
import type { LogLevel } from "./core.ts";
import type { SettingsManager } from "./services.ts";
import type { OrchRuntime } from "../runtimes.ts";
import type { Role, ThinkingLevel } from "./policy.ts";
import type { TileFirstSplit } from "./backend.ts";
import type { WorktreeConfig } from "./worktree.ts";

/** The shared agent-state vocabulary used by presence, events, and notify sinks. */
export const NOTIFY_STATES = AGENT_STATES;

export type NotifyState = (typeof NOTIFY_STATES)[number];

export type NotifyEntry = z.infer<typeof NotifyEntrySchema>;

export type HostSettings = z.infer<typeof HOST_SETTINGS>;

/** Where mail lands: `prompt` types it into the recipient's input whoever is in the pane,
 *  `prompt-unless-focused` types it in unless the human is in that pane and the recipient has a
 *  stream open, and then publishes it instead, `events` publishes it as a `message` event on the recipient's stream and
 *  leaves the input alone. */
export const MAIL_DELIVERIES = ["prompt", "prompt-unless-focused", "events"] as const;
/** The release channels orch follows: stable releases only, or betas too. */
export const UPDATE_CHANNELS = ["stable", "beta"] as const;
export type UpdateChannel = (typeof UPDATE_CHANNELS)[number];

export type MailDelivery = (typeof MAIL_DELIVERIES)[number];

/** How a desktop or plexer notification is shown: its corner, and how much of the report its title keeps. */
export interface NotificationSettings { position: NotificationPosition; title_chars: number }

/** The screen corner a plexer shows a notification in. */
export const NOTIFICATION_POSITIONS = ["top-left", "top-right", "bottom-left", "bottom-right"] as const;

export type NotificationPosition = (typeof NOTIFICATION_POSITIONS)[number];

/** Compaction point in tokens, by harness, then by that harness's model spec. A pair with no
 *  entry launches on the harness's own default. */
export type CompactionTable = Partial<Record<AdapterId, Readonly<Record<string, number>>>>;

/** Settings normalized for consumers: every section present and defaults applied. */
/** How orch proves a grant's human: the name the signer keeps the key under, and how long a challenge, a check and an approval last. */
export interface GrantSettings {
  key_name: string;
  challenge_ttl_ms: number;
  call_timeout_ms: number;
  approval_ttl_ms: number;
}

/** How orch finds and installs its own releases. */
export interface UpdateSettings {
  check: boolean;
  channel: UpdateChannel;
  registry_url: string;
  fetch_timeout_ms: number;
  install_command: readonly string[];
  install_timeout_ms: number;
}

export interface OrchSettings {
  runtime: OrchRuntime;
  enabled: { adapters: AdapterId[]; backends: BackendId[] };
  defaults: { forms: Partial<Record<AdapterId, FormId>>; extensions: Partial<Record<AdapterId, string>>; adapter?: AdapterId; backend?: BackendId; models: Partial<Record<AdapterId, string>>; thinking: ThinkingLevel; thinking_by_harness: Partial<Record<AdapterId, ThinkingLevel>>; worktree: boolean };
  fleet: { max_agents_per_pack: number; max_agents_per_tab: number; max_depth: number; max_agents_total?: number; max_agents_per_space: Record<string, number>; min_free_memory_mb: number; worker_peer_tools: boolean; cross_space: boolean; orch_peers: boolean };
  mail: { to_spawner: MailDelivery; to_worker: MailDelivery; to_orch: MailDelivery };
  models: { allowed: Partial<Record<AdapterId, string[]>>; preferred: Partial<Record<AdapterId, string[]>> };
  workers: { inherit_mcp: boolean; inherit_skills: boolean; builtin_tools: boolean; allow_tools: string[]; verify_commands: string[]; compact_at_tokens: CompactionTable };
  orchs: { append_system_prompt: string };
  agents: { env: Readonly<Record<string, string>>; writable_settings: readonly string[] };
  queue: { max_retries: number; dispatch_concurrency: number };
  retention: { ended_agents_days: number | null; ended_agent_rows_ms: number; queue_days: number; events_days: number; runs_days: number; outbox_days: number; control_outcomes_days: number; logs_days: number; sweep_interval_ms?: number };
  lock: { retries: number; interval_ms: number; stale_ms: number };
  questions?: { renag_ms: number; renag_limit: number };
  monitor: { on: readonly NotifyState[]; summary_chars: number };
  monitor_tool: { batch_ms: number; max_events_per_minute: number; tail_lines: number };
  logging: { level: LogLevel; slow_tool_ms: number; stall_ms: number; stall_poll_ms: number };
  timeouts: { dispatch_ack_ms: number; wait_ms: number; adapter_command_ms: number; notify_ms: number; spawn_attach_ms: number; spawn_attach_poll_ms: number; lock_wait_ms: number; lock_poll_ms: number; reset_ready_ms: number; reset_poll_ms: number; daemon_probe_ms: number; acp_probe_ms: number; server_ready_ms: number; session_close_ms: number; abort_gap_ms: number; machine_ms: number };
  servers: { idle_ms: number; silence_ms: number; reconnect_ms: number; backfill_messages: number };
  notify: NotifyEntry[];
  notification: NotificationSettings;
  locked_commands: { commands: readonly string[]; applies_to: readonly Role[] };
  gated_commands: readonly string[];
  denied_commands: { commands: readonly string[]; applies_to: readonly Role[] };
  settings_file: { typo_max_edits: number };
  project: { file: string };
  hosts: Record<string, HostSettings>;
  links: { ssh_command: string; ssh_keygen_command: string; ssh_keyscan_command: string; connect_timeout_s: number; keepalive_interval_s: number; keepalive_count: number; request_timeout_ms: number; deliver_timeout_ms: number; receipt_ttl_ms: number; ping_interval_ms: number; silence_timeout_ms: number; retry_after_loss_ms: number; retry_reset_after_ms: number; retry_floor_ms: number; retry_cap_ms: number; resume_max_age_ms: number };
  spaces: Record<string, string>;
  daemon: { tcp_port: number; outbox_drain_ms: number; work_tick_ms: number; liveness_poll_ms: number; bridge_reconnect_ms: number; outbox_max_attempts: number; report_timeout_ms: number; request_timeout_ms: number; reconnect_base_ms: number; reconnect_cap_ms: number; subscriber_queue_bytes: number; harness_event_batch_ms: number; harness_event_chars: number };
  pty: { scrollback_lines: number; cols: number; rows: number; term: string };
  attach: { queue_bytes: number; detach_key: string };
  doctor: { unclaimed_after_ms: number };
  grants: GrantSettings;
  update: UpdateSettings;
  tiling: { first_split: TileFirstSplit };
  worktrees: WorktreeConfig;
  counts: { tail: number; peek: number };
  council: { directory: string; scale: number; stop: CouncilStopMode; rounds: number; target_score: number; patience: number; context: CouncilContext; models: Partial<Record<AdapterId, string[]>> };
  skills: { install: boolean; store: string; link: readonly string[] };
}

/** The install-only settings: all orchd may read with no project in view. A project key is
 *  read through the merged settings of that project's directory. */
export type InstallSettings = Pick<OrchSettings, InstallOnlySection> & {
  fleet: Pick<OrchSettings["fleet"], InstallOnlyFleetKey>;
};

/** What a settings watch loads and hands on: orchd's install settings, or a client's whole value. */
export interface SettingsWatchOptions<T extends InstallSettings = InstallSettings> {
  onChange: (config: T) => void;
  onWarn?: (message: string) => void;
  debounceMs?: number;
  pollMs?: number;
  /** Load the current settings. The daemon passes `() => services.settings.reload()` so the
   *  watcher and the manager agree on one value. */
  load: () => T;
};

export interface SettingsWatch {
  stop: () => void;
  /** Re-read the settings now, as an edit would: `orch reload` asks for it. */
  reload: () => void;
};

/** Where a resolved setting's winning value came from: a flag, the project file, the
 *  install file `$ORCH_DIR/settings.json`, or orch's default. Both files are named
 *  settings.json, so the source names which. */
export type SettingSource = "flag" | "project" | "install" | "default";

/** Where an editor row's value comes from. A project value carries the install value it replaces;
 *  orchd's comes from its store, as the grant signer does. */
export type RowSource =
  | { readonly kind: "default" }
  | { readonly kind: "orchd" }
  | { readonly kind: "install" }
  | { readonly kind: "project"; readonly overrides: unknown };

/**
 * The declared shape of one setting is the contract.
 *
 * This file holds ONLY the types, so the registry that declares every setting and
 * the editor that walks them can both depend on the shape without depending on
 * each other. One setting is described in exactly one place — the registry entry —
 * and printing, editing and validating are three views of that one declaration.
 */

export type SettingKind =
  | { readonly kind: "boolean" }
  /** `whole` takes integers only. `none` is accepted when the setting may be switched off; it
   *  is stored as null. */
  | { readonly kind: "number"; readonly whole: boolean; readonly min?: number; readonly max?: number; readonly none?: true }
  | { readonly kind: "choice"; readonly choices: readonly string[] }
  | { readonly kind: "multi"; readonly choices: readonly string[] }
  /** A pick-list of delivery sinks. Each picked sink is an object: its id, the one value
   *  `fields` says it carries, and the `states` it fires on. */
  | {
    readonly kind: "sinks";
    readonly choices: readonly string[];
    readonly fields: Readonly<Record<string, { readonly name: string; readonly suggestion?: string }>>;
    readonly states: readonly string[];
    /** Fired on when a sink names no states of its own. */
    readonly defaultStates: readonly string[];
  }
  /** A per-harness model map, picked from what each harness lists; typed as JSON on the CLI. */
  | { readonly kind: "models" }
  /** A token count per harness and model, picked from what each harness lists; typed as JSON on the CLI. */
  | { readonly kind: "compaction" }
  /** A council's models per harness, picked from the models each harness lists and may launch; typed as JSON on the CLI. */
  | { readonly kind: "lineup" }
  /** The prompt entries file: entries added and removed one at a time, or another file named; typed as text on the CLI. */
  | { readonly kind: "prompt" }
  /** The human's grant signer: held by orchd, not a settings file, and set on this terminal. */
  | { readonly kind: "signer" }
  | { readonly kind: "text" }
  | { readonly kind: "list" };

export interface SettingSpec {
  /** The dotted path into settings.json, and its display name. */
  readonly key: string;
  /** How the editor sections the list ("fleet"). */
  readonly group: string;
  /** One line, shown under the cursor. */
  readonly help: string;
  readonly type: SettingKind;
  /** `install` for a key only the install file may hold; `project` for every other key. */
  readonly scope: "project" | "install";
  readonly read: (config: OrchSettings) => unknown;
  /** Absent means read-only BY DECLARATION — never by omission. */
  readonly write?: (settings: SettingsManager, value: unknown) => void;
  /** Present exactly when `write` is: what `--clear` does. Most keys remove themselves from the file. */
  readonly clear?: (settings: SettingsManager) => void;
}

/** A declared setting together with the value currently shown by the editor. */
export interface EditorSetting {
  readonly spec: SettingSpec;
  readonly value: unknown;
  readonly source: RowSource;
  /** Whether `agents.writable_settings` lets an agent write this row. */
  readonly agentWritable: boolean;
}

export interface PendingWrite {
  readonly key: string;
  readonly value: unknown;
}

export interface BrowsingState {
  readonly mode: "browsing";
  readonly settings: readonly EditorSetting[];
  readonly focusedIndex: number;
  readonly pendingWrites: readonly PendingWrite[];
  readonly reason?: string;
}

export interface EditingState {
  readonly mode: "editing";
  readonly settings: readonly EditorSetting[];
  readonly focusedIndex: number;
  readonly focused: EditorSetting;
  readonly draft: unknown;
  readonly pendingWrites: readonly PendingWrite[];
  readonly reason?: string;
}

export type EditorState = BrowsingState | EditingState;

export type EditorAction =
  | { readonly type: "move"; readonly direction: "up" | "down" }
  | { readonly type: "open" }
  | { readonly type: "cancel" }
  | { readonly type: "commit"; readonly value: unknown };

/**
 * One thing in settings.json the schema will not accept.
 *
 * A defect carries everything a person needs to decide what to do about it — where it is,
 * what they wrote there, and what is wrong with it — because nothing may act on their
 * behalf. A key one letter off a real one holds a value somebody typed on purpose, so it
 * is reported, never assumed to be junk and never removed to make the file load.
 */
export interface SettingsDefect {
  /** Dotted path into settings.json; "" when the file itself is not parseable JSON. */
  readonly path: string;
  /** What the file holds there, verbatim, so a repair can carry it to the right key. */
  readonly value: unknown;
  readonly problem: string;
  /** The current key this is most likely a misspelling of. Never a renamed key: a value
   *  whose setting no longer exists is the person's to place, not orch's to guess. */
  readonly suggestion?: string;
  /** The one value the schema accepts here, when it accepts exactly one. */
  readonly expected?: unknown;
}

/** One edit the repair screen makes to settings.json. Every one of them is a choice a
 *  person made on a defect; nothing here is ever applied automatically. */
export type SettingsRepair =
  | { readonly kind: "rename"; readonly from: string; readonly to: string }
  | { readonly kind: "set"; readonly path: string; readonly value: unknown }
  | { readonly kind: "drop"; readonly path: string };

/** What the person chose for one defect. `leave` writes nothing and is where every
 *  defect starts: quitting the screen leaves the file exactly as they wrote it. */
export type RepairChoice = "leave" | "rename" | "set" | "drop";

export interface RepairState {
  readonly defects: readonly SettingsDefect[];
  /** One choice per defect, index-aligned with `defects`. */
  readonly choices: readonly RepairChoice[];
  readonly focusedIndex: number;
  /** Why the last action was refused, shown on the status line. */
  readonly reason?: string;
}

export type RepairAction =
  | { readonly type: "move"; readonly direction: "up" | "down" }
  | { readonly type: "choose"; readonly choice: RepairChoice };

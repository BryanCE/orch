import { AGENT_NOTICE, BRIDGE_DELIVERY } from "./bridge.ts";
import { MONITOR_ENTRY } from "./lines.ts";
import { ADAPTER_ID, AGENT_ROLE, AGENT_STATE, BACKEND_ID, CALLER_KIND, GRANT_DECISION, ORCH_RUNTIME, SIGNAL_OUTCOME, SIGNER_KIND, STREAM_VERB, THINKING_LEVEL, TRANSITION_STATE } from "./enums.ts";
import { EVENT_LOG_PLACE } from "./event-log-place.ts";
import { HOST_SETTINGS } from "./host-settings.ts";
import { LANE } from "./lane.ts";
import { CALLER, GOVERNANCE, HOSTED_PROCESS, RENAME_REQUEST, SESSION_CLAIM, STORED_IDENTITY, TARGET_REQUEST, WORKER_REQUEST } from "./shapes/caller.ts";
import { COUNCIL, COUNCIL_REVIEW, COUNCIL_SENT, COUNCIL_STOP } from "./shapes/council.ts";
import { AGENT_STATUS_ROW, AGENT_VIEW, CLOSE_TARGET, ENTITY, FLEET_CAPACITY, FLEET_STATUS, ORPHAN, PANE_LABELS, PEER_FLEET_STATUS, PEER_VIEW, PENDING_QUESTION_VIEW, PRESENCE_ENTRY, REAP_CANDIDATE, RUN_RECORD, SPACE_LISTING, SPACE_ROW, registerSessionResponse } from "./shapes/fleet.ts";
import { ENROLLED_KEY, GRANT_REQUEST, SIGNER_VIEW, SIGNING_VIEW } from "./shapes/grants.ts";
import { HOST_GREETING, HOST_ID, HOST_KEY, HOST_LINK_VIEW } from "./shapes/host.ts";
import { ACCEPTED, CHECK_FINDING, NOTIFIER_CHOICE, OK, PEER_ORCH, SUBSYSTEM } from "./shapes/machine.ts";
import { ABORTED, CHROME_OUTCOME, LIFECYCLE_OUTCOME, LIFECYCLE_PLACE, LIFECYCLE_REQUEST, PANE_ACTION, PANE_OUTCOME, PEER_DRIVE, PEER_DRIVE_RESULT, SCREEN_REQUEST, SCREEN_SIZE, TAB_ACTION, TILE_AGENT, WAITED } from "./shapes/pane.ts";
import { PACK_INTAKE_REC, QUEUE_TASK_REQUEST, TASK, TASK_OPTIONS, TASK_REC } from "./shapes/queue.ts";
import { BRIDGE_NOTIFICATION, PROMPT_CHANGE, RESULT_REPORT, STATUS_PATCH } from "./shapes/reports.ts";
import { AGENT_READ, AGENT_READING } from "./shapes/session.ts";
import { BACKEND_GROUP, ENVIRONMENT_ANSWER, HARNESS_MODEL, HARNESS_TRAITS, LEASE_RESULT, ORIGIN_DECISION, RELAUNCH, SPAWNED, SPAWNED_AGENT, SPAWN_AGENT, SPAWN_REGISTRATION, SPAWN_WORKTREE, agentWorktreeSchema } from "./shapes/spawn.ts";
import { nonBlank, optionalText } from "./shapes/text.ts";
import { REVIEW_ITEM, WORKTREES_CLEANED, WORKTREE_ACTED } from "./shapes/worktree.ts";
import { SIGNER_KINDS } from "../types/store.ts";
import { z } from "zod";

/** A session's watch: who watches, and the event place it goes on from. */
const WATCH = z.object({ caller: CALLER, place: EVENT_LOG_PLACE.optional() }).meta({ id: "WatchParams" });

/** Two leading orchs, by id, that the human pairs or parts. */
const ORCH_PAIR = z.object({ caller: CALLER, orchs: z.tuple([nonBlank, nonBlank]) }).meta({ id: "OrchPairParams" });

export const RPC_PARAMS = {
  "daemon-status": z.undefined(),
  /** `stream` is the pid, on this machine, of a CLI stream (`orch events`, `orch monitor`) that
   *  `orch close --stream` ends; a subscriber that is not one leaves it out. */
  // `caller` names who watches, so orchd knows which agent has a stream open, and `verb` which
  // stream it is: a caller holds one `monitor` stream at a time.
  "subscribe-events": z.object({ place: EVENT_LOG_PLACE.optional(), stream: z.number().int().positive().optional(), verb: STREAM_VERB.optional(), caller: CALLER.optional() }),
  watch: WATCH,
  "environment-labels": z.object({ id: nonBlank }),
  "peer-view": z.object({
    ownKey: nonBlank,
    keys: z.array(z.string()).optional(),
    allSpaces: z.boolean().optional(),
    projectRoot: z.string().optional(),
  }),
  notify: BRIDGE_NOTIFICATION,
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
  "setup-integrate": z.object({ adapters: z.array(ADAPTER_ID), runtime: ORCH_RUNTIME, copy: z.boolean() }),
  /** Which notifiers this machine can deliver through. */
  "notifier-probe": z.object({ host: z.string().min(1).nullable() }),
  /** Which plexers are installed and usable on this machine. */
  "plexers-available": z.undefined(),
  /** Send a test event in this state to every configured sink. */
  "notify-test": z.object({ state: TRANSITION_STATE }),
  "clear-session": TARGET_REQUEST,
  /** Cancel an agent's current turn, wherever it runs. A kill verb: never gated by a lease. */
  abort: TARGET_REQUEST,
  "spawn-headless": GOVERNANCE.extend({
    form: SPAWN_REGISTRATION.shape.form.nullable(),
    key: nonBlank,
    name: nonBlank,
    spawner: z.string().nullable(),
    worktree: agentWorktreeSchema.optional(),
    adapter: nonBlank,
    model: nonBlank,
    thinking: THINKING_LEVEL,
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
    role: AGENT_ROLE,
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
    worktree: SPAWN_WORKTREE.nullable(),
    /** The queue lane every agent drains; null for no lane. */
    lane: LANE.nullable(),
  }),
  /** Convene a council: launch each member read-only, with its own directory under the council's
   *  as the one place it writes. `tab` is the members' tab; none takes the council's name. */
  "council-convene": GOVERNANCE.extend({
    ...COUNCIL,
    members: z.array(TILE_AGENT).min(1),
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
    agent: TILE_AGENT,
    plexer: nonBlank.nullable(),
    cwd: nonBlank,
    worktree: SPAWN_WORKTREE.nullable(),
  }),
  /** List, open, rename, close or focus a tab of the caller's plexer. */
  tab: GOVERNANCE.extend({ action: TAB_ACTION }),
  "agent-closed": GOVERNANCE.extend({ key: nonBlank }),
  /** Record an agent orch did not spawn, found in a pane on this machine, as the caller's: orchd
   *  reads the process that pane runs. Every other axis is the registration's. */
  "adopt-agent": SPAWN_REGISTRATION.omit({ process: true, placed: true, project: true }).extend({ backendId: nonBlank, handle: nonBlank }).extend(GOVERNANCE.shape),
  detach: TARGET_REQUEST,
  adopt: GOVERNANCE.extend({ targets: z.array(nonBlank).optional(), all: z.boolean().optional() }),
  rename: RENAME_REQUEST,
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
  "space-rename": RENAME_REQUEST,
  "space-delete": TARGET_REQUEST,
  grants: z.undefined(),
  hosts: z.undefined(),
  "host-check": z.object({ name: nonBlank }),
  "host-forget": z.object({ name: nonBlank }),
  /** The keys a host presents right now, for the human adding it to confirm. */
  "host-scan": z.object({ caller: CALLER, host: HOST_SETTINGS }),
  /** Trust these keys for a host's links from now on, in place of any it presented before. */
  "host-trust": z.object({ caller: CALLER, host: HOST_SETTINGS, keys: z.array(HOST_KEY) }),
  /** orch's public key, made the first time it is asked for, and how to authorize it on a host by hand. */
  "host-key": z.object({ host: HOST_SETTINGS }),
  /** Log in to a host once as the person, in a terminal orchd holds under `key`, to put orch's key
   *  in place there. The login's screen streams on this connection, a snapshot first, and ends
   *  when the login does; letting go of it ends the login. */
  "host-authorize": z.object({ caller: CALLER, host: HOST_SETTINGS, key: nonBlank, ...SCREEN_SIZE.shape }),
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
  "peer-attach-screen": SCREEN_REQUEST,
  /** Keystrokes for a screen this connection is attached to. */
  "screen-input": z.object({ key: nonBlank, data: z.string() }),
  /** The viewer's terminal size, for a screen this connection is attached to. */
  "screen-resize": SCREEN_REQUEST,
  /** Stop streaming one screen on this connection. The agent keeps running. */
  "screen-detach": z.object({ key: nonBlank }),
  grant: GOVERNANCE.extend({ target: nonBlank, decision: GRANT_DECISION }),
  /** garm asks for the challenge the human signs to approve one request. */
  "grant-challenge": TARGET_REQUEST,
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
  "queue-cancel": QUEUE_TASK_REQUEST,
  "queue-edit": GOVERNANCE.extend({ target: nonBlank, by: nonBlank, text: nonBlank }),
  "queue-take-on": GOVERNANCE.extend({ target: nonBlank, taker: nonBlank }),
  "queue-reap": QUEUE_TASK_REQUEST,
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
  /** Two leading orchs the human pairs, so each may list and message the other. */
  "orch-pair": ORCH_PAIR,
  /** Two paired leading orchs the human parts. */
  "orch-unpair": ORCH_PAIR,
  /** One mail the caller sent or received, by its id or the start of it. */
  "mail-text": z.object({ caller: CALLER, code: nonBlank }),
  question: AGENT_NOTICE,
  "drop-question": z.object({ agentId: nonBlank, questionId: nonBlank }),
  "await-answer": z.object({ agentId: nonBlank, questionId: nonBlank, waitMs: z.number().int().positive() }),
  /** One long poll for a session: the first monitor lines its watch renders and the first deliveries
   *  to its agent, answered together, or none once `waitMs` passes. */
  "await-pushes": z.object({
    watch: WATCH.optional(),
    attach: z.object({ key: nonBlank }).optional(),
    waitMs: z.number().int().positive(),
  }),
  questions: z.object({ caller: CALLER, all: z.boolean().optional() }),
  ack: z.object({ id: nonBlank }),
  "control-outcome": z.object({
    id: nonBlank,
    key: nonBlank,
    command: nonBlank,
    requested: z.record(z.string(), z.unknown()).optional(),
    applied: z.object({ model: z.string(), thinking: THINKING_LEVEL.optional() }).optional(),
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
  "subscribe-events": z.object({ subscribed: z.literal(true), place: EVENT_LOG_PLACE }),
  watch: z.object({ watching: z.literal(true), place: EVENT_LOG_PLACE }),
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
  status: FLEET_STATUS,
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
  "peer-status": PEER_FLEET_STATUS,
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
  grant: z.object({ id: z.string(), decision: GRANT_DECISION, expiresAt: z.number().nullable() }),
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
  capacity: FLEET_CAPACITY,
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
  "orch-pair": OK,
  "orch-unpair": OK,
  "mail-text": z.object({ id: z.string(), text: z.string() }),
  question: OK,
  "drop-question": OK,
  "await-answer": z.discriminatedUnion("state", [
    z.object({ state: z.literal("answered"), answer: z.string(), optionId: z.string().nullable() }),
    z.object({ state: z.literal("dropped") }),
    z.object({ state: z.literal("pending") }),
  ]),
  /** `place` is where the watch stands now, null without a watch. A watch whose place the log no
   *  longer holds goes on from the current place. */
  "await-pushes": z.object({
    place: EVENT_LOG_PLACE.nullable(),
    deliveries: z.array(BRIDGE_DELIVERY),
    monitor: z.array(MONITOR_ENTRY),
  }),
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

export type RpcMethod = keyof typeof RPC_PARAMS;

export type ParamsOf<M extends RpcMethod> = z.infer<(typeof RPC_PARAMS)[M]>;

export type ResultOf<M extends RpcMethod> = z.infer<(typeof RPC_RESULTS)[M]>;

const RESULTS_BY_METHOD: { [M in RpcMethod]: z.ZodType<ResultOf<M>> } = RPC_RESULTS;

/** Parse the daemon's reply at the socket seam before the client trusts its result. */
export function daemonResult<M extends RpcMethod>(method: M, value: unknown): ResultOf<M> {
  try {
    return RESULTS_BY_METHOD[method].parse(value);
  } catch (error: unknown) {
    if (error instanceof z.ZodError) {
      throw new Error(`${method}: orchd answered a result that is not its schema: ${error.message}`);
    }
    throw error;
  }
}

export function isRpcMethod(value: unknown): value is RpcMethod {
  return typeof value === "string" && Object.prototype.hasOwnProperty.call(RPC_PARAMS, value);
}

export type GovernedMethod =
  | "dispatch" | "steer" | "message" | "answer" | "set-model" | "lifecycle" | "clear-session" | "abort" | "spawn-headless" | "spawn" | "tile" | "tab" | "council-convene" | "council-round" | "council-steer" | "council-close"
  | "agent-closed" | "agent-pane" | "agent-worktree" | "adopt-agent" | "detach" | "adopt" | "rename" | "reap" | "reap-candidates" | "reclaim" | "set-handle"
  | "space-create" | "space-rename" | "space-delete" | "grant" | "grant-challenge" | "grant-signed" | "grant-test" | "grant-signer-set" | "update"
  | "queue-cancel" | "queue-edit" | "queue-take-on" | "queue-reap" | "queue-intake" | "clean" | "settings-read" | "settings-write" | "skills-install" | "prompt-entries";

/** Methods that say who is on the other end of a connection. */
export type IdentityMethod = "register-session" | "claim-identity" | "peer-hello";

/** Methods the RPC server answers itself, because what they hold or decide belongs to the
 *  connection, not to a handler: identity, a watch, and the long poll for pushes. */
export type ConnectionMethod = IdentityMethod | "watch" | "await-pushes";

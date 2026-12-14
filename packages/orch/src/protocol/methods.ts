import { AGENT_NOTICE, BRIDGE_DELIVERY } from "./bridge.ts";
import { MONITOR_ENTRY } from "./lines.ts";
import { ADAPTER_ID, AGENT_ROLE, BACKEND_ID, CALLER_KIND, GRANT_DECISION, ORCH_RUNTIME, SIGNAL_OUTCOME, SIGNER_KIND, SPACE_HOME_CREATE, SPACE_HOME_DELETE, SPACE_HOME_RENAME, STREAM_VERB, THINKING_LEVEL, TRANSITION_STATE } from "./enums.ts";
import { EVENT_LOG_PLACE } from "./event-log-place.ts";
import { HOST_SETTINGS } from "./host-settings.ts";
import { LANE } from "./lane.ts";
import { CALLER, GOVERNANCE, HOSTED_PROCESS, RENAME_REQUEST, SESSION_CLAIM, STORED_IDENTITY, TARGET_REQUEST, WORKER_REQUEST } from "./shapes/caller.ts";
import { COUNCIL, COUNCIL_REVIEW, COUNCIL_SENT, COUNCIL_STOP } from "./shapes/council.ts";
import { AGENT_STATUS_ROW, AGENT_VIEW, CLOSE_TARGET, ENTITY, FLEET_CAPACITY, FLEET_STATUS, ORPHAN, PANE_LABELS, PEER_FLEET_STATUS, PEER_VIEW, PENDING_QUESTION_VIEW, PRESENCE_ENTRY, REAP_CANDIDATE, RUN_RECORD, SPACE_LISTING, SPACE_ROW, registerSessionResponse } from "./shapes/fleet.ts";
import { ENROLLED_KEY, GRANT_REQUEST, SIGNER_VIEW, SIGNING_VIEW } from "./shapes/grants.ts";
import { HOST_GREETING, HOST_ID, HOST_KEY, HOST_LINK_VIEW } from "./shapes/host.ts";
import { ACCEPTED, CHECK_FINDING, MESSAGE_SENT, NOTIFIER_CHOICE, OK, PEER_ORCH, SUBSYSTEM } from "./shapes/machine.ts";
import { ABORTED, CHROME_OUTCOME, LIFECYCLE_OUTCOME, LIFECYCLE_PLACE, LIFECYCLE_REQUEST, PANE_ACTION, PANE_OUTCOME, PEER_DRIVE, PEER_DRIVE_RESULT, SCREEN_REQUEST, SCREEN_SIZE, TAB_ACTION, TILE_AGENT, WAIT_UNTIL, WAITED } from "./shapes/pane.ts";
import { PACK_INTAKE_REC, QUEUE_TASK_REQUEST, TASK, TASK_OPTIONS, TASK_REC } from "./shapes/queue.ts";
import { BRIDGE_NOTIFICATION, PROMPT_CHANGE, RESULT_REPORT, STATUS_PATCH } from "./shapes/reports.ts";
import { AGENT_READ, AGENT_READING } from "./shapes/session.ts";
import { BACKEND_GROUP, ENVIRONMENT_ANSWER, HARNESS_MODEL, HARNESS_TRAITS, LEASE_RESULT, ORIGIN_DECISION, RELAUNCH, SPAWNED, SPAWNED_AGENT, SPAWN_AGENT, SPAWN_REGISTRATION, SPAWN_WORKTREE, agentWorktreeSchema, environmentAnswerFields } from "./shapes/spawn.ts";
import { nonBlank, optionalText } from "./shapes/text.ts";
import { REVIEW_ITEM, WORKTREES_CLEANED, WORKTREE_ACTED } from "./shapes/worktree.ts";
import { SIGNER_KINDS } from "../types/store.ts";
import { JSON_VALUE } from "./shapes/json.ts";
import { z } from "zod";

const WATCH = z.strictObject({ caller: CALLER, place: EVENT_LOG_PLACE.optional() }).meta({ id: "WatchRequest", description: "A session's watch: who watches, and the event place it goes on from." });

const ORCH_PAIR = z.strictObject({ caller: CALLER, orchs: z.tuple([nonBlank, nonBlank]).describe("The ids of the two leading orchs.") }).meta({ id: "OrchPairRequest", description: "Two leading orchs, by id, that the human pairs or parts." });

function adaptersOf(description: string) {
  return z.array(ADAPTER_ID).describe(description);
}

function backendsOf(description: string) {
  return z.array(BACKEND_ID).describe(description);
}

/** A linked host's name, as a request names the host it acts on. */
const HOST_NAME = z.string().min(1);

/** A governed request on a linked host, or on this machine when `host` is null. */
function onHost<S extends z.ZodRawShape>(hostDescription: string, shape: S) {
  return GOVERNANCE.extend({ host: HOST_NAME.nullable().describe(hostDescription), ...shape });
}

const PROJECT_NAME = z.string().min(1);

export const RPC_PARAMS = {
  "daemon-status": z.undefined(),
  // `caller` names who watches, so orchd knows which agent has a stream open, and `verb` which
  // stream it is: a caller holds one `monitor` stream at a time.
  "subscribe-events": z.strictObject({ place: EVENT_LOG_PLACE.optional(), stream: z.number().int().positive().optional().describe("The pid, on this machine, of a CLI stream (`orch events`, `orch monitor`) that `orch close --stream` ends; a subscriber that is not one leaves it out."), verb: STREAM_VERB.optional(), caller: CALLER.optional() }),
  watch: WATCH,
  "environment-labels": z.strictObject({ id: nonBlank.describe("The id of the environment whose labels are read.") }),
  "peer-view": z.strictObject({
    ownKey: nonBlank.describe("The key of the caller's own agent."),
    keys: z.array(z.string()).optional().describe("The keys of the agents to view, when some are named."),
    allSpaces: z.boolean().optional().describe("Whether the view covers every space, not only the caller's."),
    projectRoot: z.string().optional().describe("The project root the view is limited to, when one is given."),
  }),
  notify: BRIDGE_NOTIFICATION,
  "report-status": z.strictObject({ key: nonBlank.describe("The key of the agent reporting its status."), status: STATUS_PATCH }),
  "report-result": z.strictObject({ key: nonBlank.describe("The key of the agent reporting its result."), result: RESULT_REPORT }),
  /** A prompt the agent's session took. `delivery` is the one that carried it; null when the
   *  prompt came from somewhere else: its launch, or a person at its terminal. */
  "report-prompt": z.strictObject({ key: nonBlank.describe("The key of the agent whose session took the prompt."), prompt: z.string().describe("The text of the prompt the session took."), delivery: z.strictObject({ id: nonBlank.describe("The id of the delivery that carried the prompt."), action: z.enum(["dispatch", "message", "answer"]).describe("What the delivery asked the agent to do: dispatch, message or answer.") }).nullable().describe("The delivery that carried the prompt, or null when it came from somewhere else.") }),
  /** Events of the agent's harness, as its extension saw them: each one's name in the harness's own words, when it happened, and a summary. */
  "report-harness-event": z.strictObject({ key: nonBlank.describe("The key of the agent whose harness produced the events."), events: z.array(z.strictObject({ event: nonBlank.describe("The event's name, in the harness's own words."), at: z.number().int().describe("When the event happened, in epoch milliseconds."), summary: z.string().describe("A summary of the event.") })).min(1).describe("The harness events the agent's extension saw, at least one.") }),
  /** One tool call an agent is about to make. */
  "tool-gate": z.strictObject({ key: nonBlank.describe("The key of the agent about to make the tool call."), cwd: nonBlank.describe("The directory the tool call runs in."), tool: nonBlank.describe("The name of the tool the agent is about to call."), input: JSON_VALUE, command: z.string().nullable().describe("The shell command line of the tool call, or null for a tool that runs none."), env: z.record(z.string(), z.string()).describe("The read-only env of the agent's launch, raw; orchd reads it.") }),
  "command-lock": z.strictObject({ command: nonBlank.describe("The command the lock is taken for."), cwd: nonBlank.describe("The directory the command runs in."), pid: z.number().int().positive().describe("The caller's own process on this machine: orchd reads its identity from the OS."), agent: z.string().nullable().describe("The agent the caller runs as, or null when it runs as none."), held: z.array(z.string()).describe("The command patterns the caller is waiting for, held by other live processes."), waitingSince: z.number().describe("When the caller began waiting for the lock, in epoch milliseconds."), hold: z.boolean().describe("True: the reply comes when the command may run or the wait limit has passed.") }),
  "command-unlock": z.strictObject({ pid: z.number().int().positive().describe("The caller's own process on this machine, whose locks are released.") }),
  /** Add each text as one task, in order, under one scope and one set of options. All land or none do. */
  enqueue: z.strictObject({
    enqueuedBy: nonBlank.describe("Who adds the tasks."),
    texts: z.tuple([nonBlank]).rest(nonBlank).describe("The text of each task, in order, at least one."),
    opts: TASK_OPTIONS,
    scope: z.strictObject({ agentId: nonBlank.optional().describe("The agent the tasks are queued for."), packId: nonBlank.optional().describe("The pack the tasks are queued in."), spaceId: nonBlank.optional().describe("The space the tasks are queued in.") }).describe("Where the tasks are queued: an agent, a pack, or a space."),
  }),
  status: z.strictObject({ caller: z.string().nullable().describe("The caller whose status is read, or null for none.") }),
  attach: z.strictObject({ key: nonBlank.describe("The key of the agent to attach to.") }),
  /** `worker` wraps the text in the worker header for that harness and context; absent sends it as written. */
  dispatch: GOVERNANCE.extend({ target: nonBlank.describe("The agent the text is dispatched to, as the caller names it."), text: nonBlank.describe("The text dispatched to the agent."), worker: WORKER_REQUEST.optional() }),
  message: GOVERNANCE.extend({ target: nonBlank.describe("The agent the message is sent to, as the caller names it."), text: nonBlank.describe("The text of the message."), questionId: nonBlank.optional().describe("When the target is asking, the question this answers. Refused unless it is the one pending.") }),
  "set-model": GOVERNANCE.extend({ target: nonBlank.describe("The agent whose model is set, as the caller names it."), model: nonBlank.describe("The model to set on the agent.") }),
  /** Reload or restart an agent's harness where it runs, and answer once its bridge is back. */
  lifecycle: GOVERNANCE.extend({ target: nonBlank.describe("The agent whose harness is reloaded or restarted, as the caller names it."), request: LIFECYCLE_REQUEST }),
  /** Re-read settings.json now, as an edit would. */
  "settings-reload": z.undefined(),
  /** The settings files as they stand: the global file, and `project`'s file when it has one.
   *  With `host`, that linked host's, read by its orchd. */
  "settings-read": GOVERNANCE.extend({ host: HOST_NAME.optional().describe("The linked host whose settings file is read, or absent for this machine."), project: PROJECT_NAME.optional().describe("The project whose settings file is read, when one is given.") }),
  /** One file's change: the text the client read and the text it made. orchd applies the keys
   *  that changed to the file as it is now. Null `project` is the global file. */
  "settings-write": onHost("The linked host whose settings file is written, or null for this machine.", { project: PROJECT_NAME.nullable().describe("The project whose settings file is written, or null for the global file."), base: z.string().nullable().describe("The settings file text the client read, or null when there was none."), next: z.string().describe("The settings file text the client wants written.") }),
  "skills-install": onHost("The linked host the skills are installed on, or null for this machine.", { store: z.string().min(1).describe("The directory the skills are stored in."), link: z.array(z.string().min(1)).describe("The skill paths to link into the harnesses.") }),
  "prompt-entries": onHost("The linked host the prompt entries are changed on, or null for this machine.", { project: PROJECT_NAME.nullable().describe("The project whose prompt entries are changed, or null for the global file."), change: PROMPT_CHANGE }),
  /** What each named harness says it can run, read by orchd through that harness's adapter. */
  "harness-catalogues": z.strictObject({ harnesses: adaptersOf("The harnesses whose catalogues are read."), host: HOST_NAME.nullable().describe("The linked host the catalogues are read from, or null for this machine.") }),
  /** Forget every stored model catalogue and ask the harnesses again; answers once all have. */
  "catalogue-refresh": z.strictObject({ host: HOST_NAME.nullable().describe("The linked host whose catalogues are refreshed, or null for this machine.") }),
  /** Admit a model on a harness by orch's policy and orchd's catalogue. `agent` names the running
   *  agent the model is for, whose refusal points at a harness that offers it; null for a launch. */
  "admit-model": z.strictObject({ harness: ADAPTER_ID, model: nonBlank.describe("The model to admit."), agent: nonBlank.nullable().describe("The running agent the model is for, or null for a launch.") }),
  /** Re-read settings.json, then rewrite each enabled harness's file the settings no longer match. */
  "harness-files-sync": z.undefined(),
  /** Run doctor's checks in orchd. `fix` applies every safe fix and each one those uncover;
   *  `only` narrows it to the named checks' fixes, destructive ones included, applied once. */
  doctor: z.strictObject({ fix: z.boolean().describe("Whether doctor applies every safe fix, and each one those uncover."), only: z.array(nonBlank).optional().describe("The checks whose fixes are applied, when the run is narrowed to some."), project: nonBlank.describe("The CLI's project directory: doctor checks its project file, never orchd's own directory.") }),
  /** Probe this machine for the selected harnesses' and plexers' binaries. */
  "setup-prerequisites": z.strictObject({ adapters: adaptersOf("The harnesses whose binaries are probed."), backends: backendsOf("The plexers whose binaries are probed.") }),
  /** Install the named missing prerequisites of the selected harnesses and plexers, in order. */
  "setup-install": z.strictObject({ adapters: adaptersOf("The harnesses whose missing prerequisites are installed."), backends: backendsOf("The plexers whose missing prerequisites are installed."), bins: z.array(nonBlank).describe("The named missing prerequisites to install, in order.") }),
  /** Install each harness's integration, wire orch's bins onto PATH, point the entrypoint at the runtime. */
  "setup-integrate": z.strictObject({ adapters: adaptersOf("The harnesses whose integration is installed."), runtime: ORCH_RUNTIME, copy: z.boolean().describe("Whether shims are copied into place instead of symlinked.") }),
  /** Which notifiers this machine can deliver through. */
  "notifier-probe": z.strictObject({ host: HOST_NAME.nullable().describe("The linked host to probe, or null for this machine.") }),
  /** Which plexers are installed and usable on this machine. */
  "plexers-available": z.undefined(),
  /** Send a test event in this state to every configured sink. */
  "notify-test": z.strictObject({ state: TRANSITION_STATE }),
  "clear-session": TARGET_REQUEST,
  /** Cancel an agent's current turn, wherever it runs. A kill verb: never gated by a lease. */
  abort: TARGET_REQUEST,
  "spawn-headless": GOVERNANCE.extend({
    form: SPAWN_REGISTRATION.shape.form.nullable().describe("The form the launched agent takes, or null when it has none."),
    key: nonBlank.describe("The key the launched agent is registered under."),
    name: nonBlank.describe("The name to give the launched agent."),
    spawner: z.string().nullable().describe("The spawning agent, or null when none spawns it."),
    worktree: agentWorktreeSchema.optional(),
    adapter: nonBlank.describe("The adapter that drives the launched agent's harness."),
    model: nonBlank.describe("The model the launched agent runs on."),
    thinking: THINKING_LEVEL,
    prompt: nonBlank.nullable().describe("The first prompt. Null only for a spawn on a linked host, whose agent idles there for a dispatch."),
    /** The prompt's worker header, composed where the agent launches with its project's rules. Absent: the prompt is sent as written. */
    worker: WORKER_REQUEST.optional(),
    cwd: optionalText.describe("The directory the launched agent starts in, or absent when none is given."),
    project: nonBlank.describe("The agent's project directory on the host that launches it."),
    readOnly: SPAWN_AGENT.shape.readOnly.describe("Set for a read-only agent: the request. The host that launches builds its policy from its project."),
    /** A worker's session leaves out the tools that drive or watch other agents. */
    role: AGENT_ROLE,
    lane: LANE.nullable().describe("The queue lane the agent drains; null for no lane."),
    host: nonBlank.optional().describe("A host from settings.hosts to run the agent on, over its link; absent runs it here."),
  }),
  /** Launch named agents for the caller, in its plexer on this machine, headless, or on a linked
   *  host. orchd admits the spawn, places it, and launches each agent; `plexer` is --plexer. */
  spawn: GOVERNANCE.extend({
    form: SPAWN_REGISTRATION.shape.form.nullable().describe("The form the launched agents take, or null when they have none."),
    agents: z.array(SPAWN_AGENT).min(1).describe("The agents to launch, at least one."),
    plexer: nonBlank.nullable().describe("The plexer the agents launch in, or null when none is named."),
    cwd: nonBlank.describe("The directory the agents start in."),
    tab: nonBlank.nullable().describe("The plexer tab the agents launch in, or null when none is named."),
    space: nonBlank.nullable().describe("The space the agents are grouped under, or null for none."),
    host: nonBlank.nullable().describe("The linked host the agents launch on, or null to launch here."),
    worktree: SPAWN_WORKTREE.nullable(),
    lane: LANE.nullable().describe("The queue lane every agent drains, or null for no lane."),
  }),
  /** Convene a council: launch each member read-only, with its own directory under the council's
   *  as the one place it writes. `tab` is the members' tab; none takes the council's name. */
  "council-convene": GOVERNANCE.extend({
    ...COUNCIL,
    members: z.array(TILE_AGENT).min(1).describe("The members to convene, at least one."),
    form: SPAWN_REGISTRATION.shape.form.nullable().describe("The form the members take, or null when they have none."),
    plexer: nonBlank.nullable().describe("The plexer the members launch in, or null when none is named."),
    tab: nonBlank.nullable().describe("The tab the members launch in, or null to use the council's name."),
    space: nonBlank.nullable().describe("The space the members are grouped under, or null for none."),
  }),
  /** Send a council's next round onto each member's conversation. `subject` is what the convener
   *  tells them: the subject, and from the second round what changed. */
  "council-round": GOVERNANCE.extend({ ...COUNCIL, subject: nonBlank.describe("What the convener tells the members: the subject, and from the second round what changed.") }),
  /** Message every member still writing a council's current round: one message, mid-round. */
  "council-message": GOVERNANCE.extend({ ...COUNCIL, text: nonBlank.describe("The message every member still writing receives, mid-round.") }),
  /** Close a council and every member still running. */
  "council-close": GOVERNANCE.extend(COUNCIL),
  "council-scores": z.strictObject(COUNCIL),
  /** Add one agent to an open tab of the caller's plexer, where the tiling planner puts it. */
  tile: GOVERNANCE.extend({
    tab: nonBlank.describe("The open tab of the caller's plexer the agent is added to."),
    agent: TILE_AGENT,
    plexer: nonBlank.nullable().describe("The plexer the tab is in, or null when none is named."),
    cwd: nonBlank.describe("The directory the agent starts in."),
    worktree: SPAWN_WORKTREE.nullable(),
  }),
  /** List, open, rename, close or focus a tab of the caller's plexer. */
  tab: GOVERNANCE.extend({ action: TAB_ACTION }),
  "agent-closed": GOVERNANCE.extend({ key: nonBlank.describe("The key of the agent that closed.") }),
  /** Record an agent orch did not spawn, found in a pane on this machine, as the caller's: orchd
   *  reads the process that pane runs. Every other axis is the registration's. */
  "adopt-agent": SPAWN_REGISTRATION.omit({ process: true, placed: true, project: true }).extend({ backendId: nonBlank.describe("The id of the plexer backend that holds the agent."), handle: nonBlank.describe("The plexer handle of the agent's pane.") }).extend(GOVERNANCE.shape),
  detach: TARGET_REQUEST,
  adopt: GOVERNANCE.extend({ targets: z.array(nonBlank).optional().describe("The agents to adopt, by target, when some are named."), all: z.boolean().optional().describe("Whether to adopt every agent found on this machine, rather than the named targets.") }),
  rename: RENAME_REQUEST,
  reap: GOVERNANCE.extend({ target: nonBlank.optional().describe("The agent to reap, when one is named."), dead: z.boolean().optional().describe("Whether to reap the agents known to be dead.") }),
  "reap-candidates": GOVERNANCE,
  reclaim: GOVERNANCE.extend({ target: nonBlank.describe("The agent to reclaim, as the caller names it."), relaunch: RELAUNCH.optional() }),
  "set-handle": GOVERNANCE.extend({ target: nonBlank.describe("The agent whose plexer handle is set, as the caller names it."), handle: nonBlank.describe("The new plexer handle of the agent's pane.") }),
  /** Every space, with whether the plexer settings name holds a home for it. */
  spaces: z.undefined(),
  /** Focus a space's home in the plexer settings name. */
  "space-focus": z.strictObject({ target: nonBlank.describe("The space to focus.") }),
  /** Create a space, and its home in the plexer settings name when that plexer holds homes. */
  "space-create": GOVERNANCE.extend({ name: nonBlank.describe("The name of the space to create."), cwd: nonBlank.describe("The directory the space is rooted at.") }),
  "space-rename": RENAME_REQUEST,
  "space-delete": TARGET_REQUEST,
  grants: z.undefined(),
  hosts: z.undefined(),
  "host-check": z.strictObject({ name: nonBlank.describe("The name of the linked host to check.") }),
  "host-forget": z.strictObject({ name: nonBlank.describe("The name of the linked host to forget.") }),
  /** The keys a host presents right now, for the human adding it to confirm. */
  "host-scan": z.strictObject({ caller: CALLER, host: HOST_SETTINGS }),
  /** Trust these keys for a host's links from now on, in place of any it presented before. */
  "host-trust": z.strictObject({ caller: CALLER, host: HOST_SETTINGS, keys: z.array(HOST_KEY).describe("The keys to trust for the host's links, in place of any presented before.") }),
  /** orch's public key, made the first time it is asked for, and how to authorize it on a host by hand. */
  "host-key": z.strictObject({ host: HOST_SETTINGS }),
  /** Log in to a host once as the person, in a terminal orchd holds under `key`, to put orch's key
   *  in place there. The login's screen streams on this connection, a snapshot first, and ends
   *  when the login does; letting go of it ends the login. */
  "host-authorize": z.strictObject({ caller: CALLER, host: HOST_SETTINGS, key: nonBlank.describe("The key of the terminal orchd holds the login in."), ...SCREEN_SIZE.shape }),
  /** From a linked host's orchd: whether each of these processes on this host is alive. */
  "peer-alive": z.strictObject({ processes: z.array(HOSTED_PROCESS).describe("The processes on this host whose liveness is asked for.") }),
  /** From a linked host's orchd: a drive or kill verb on an agent it asked this host to run. */
  "peer-drive": PEER_DRIVE,
  /** From a linked host's orchd: read an agent it asked this host to run. */
  "peer-read": z.strictObject({ key: nonBlank.describe("The key of the agent to read."), read: AGENT_READ }),
  /** From a linked host's orchd: the pending questions of the agents it asked this host to run. */
  "peer-questions": z.strictObject({}),
  /** The grant requests this host holds for the asking host's human to decide. */
  "peer-grants": z.strictObject({}),
  /** The asking host's human decided request `id`. */
  "peer-grant": z.strictObject({ id: nonBlank.describe("The id of the grant request the human decided."), decided: ORIGIN_DECISION.describe("The human's decision on the request: approve for a time to live, or deny.") }),
  /** From a linked host's orchd: the status rows of the agents it asked this host to run. */
  "peer-status": z.strictObject({}),
  /** Read an agent's result or session tail wherever it runs: here, or over its host's link. */
  "agent-read": z.strictObject({ caller: CALLER, key: nonBlank.describe("The key of the agent to read."), read: AGENT_READ }),
  /** Work the pane an agent sits in, wherever it runs: here, or through its host's orchd. */
  "agent-pane": GOVERNANCE.extend({ target: nonBlank.describe("The agent whose pane is worked, as the caller names it."), action: PANE_ACTION }),
  /** Answer once an agent reports a state, or once the timeout passes, wherever it runs. */
  "agent-wait": z.strictObject({ caller: CALLER, target: nonBlank.describe("The agent to wait for, as the caller names it."), until: WAIT_UNTIL.describe("What the wait holds for."), timeoutMs: z.number().int().positive().describe("How long to wait, in milliseconds, before answering.") }),
  /** Every finished agent's branch waiting for review, read on the host its worktree is on. */
  reviews: z.undefined(),
  /** Land an agent's branch on its base, or remove its worktree, on the host the worktree is on. */
  "agent-worktree": GOVERNANCE.extend({ key: nonBlank.describe("The key of the agent whose worktree is acted on."), action: z.enum(["land", "remove"]).describe("What to do with the worktree: land its branch on its base, or remove it.") }),
  /** From a linked host's orchd: review, land or remove the worktree of an agent it asked this host to run. */
  "peer-worktree": z.strictObject({ key: nonBlank.describe("The key of the agent whose worktree is acted on."), action: z.enum(["review", "land", "remove"]).describe("What to do with the worktree: review, land or remove it.") }),
  /** End every CLI stream (`orch events`, `orch monitor`) subscribed to this orchd. */
  "end-streams": z.undefined(),
  /** Stream an agent's screen on this connection, wherever it runs: from the holder here, or
   *  relayed from its host's orchd over the link. Screen lines follow until it ends or the
   *  connection closes, a snapshot first. The snapshot can arrive before the reply. */
  "attach-screen": z.strictObject({ caller: CALLER, key: nonBlank.describe("The key of the agent whose screen is streamed."), ...SCREEN_SIZE.shape }),
  /** From a linked host's orchd: stream the screen of an agent it asked this host to run. */
  "peer-attach-screen": SCREEN_REQUEST,
  /** Keystrokes for a screen this connection is attached to. */
  "screen-input": z.strictObject({ key: nonBlank.describe("The key of the agent whose screen receives the keystrokes."), data: z.string().describe("The keystrokes sent to the screen.") }),
  /** The viewer's terminal size, for a screen this connection is attached to. */
  "screen-resize": SCREEN_REQUEST,
  /** Stop streaming one screen on this connection. The agent keeps running. */
  "screen-detach": z.strictObject({ key: nonBlank.describe("The key of the screen to stop streaming on this connection.") }),
  grant: GOVERNANCE.extend({ target: nonBlank.describe("The grant request the decision applies to."), decision: GRANT_DECISION }),
  /** garm asks for the challenge the human signs to approve one request. */
  "grant-challenge": TARGET_REQUEST,
  /** `orch grant test`: with `test` null, record a request that approves nothing; with the test's
   *  id, use its signed approval once. */
  "grant-test": GOVERNANCE.extend({ test: z.string().regex(/^[0-9a-f]{32}$/).nullable().describe("The id of the test whose signed approval is used once, or null to record a request that approves nothing.") }),
  "grant-signed": GOVERNANCE.extend({ target: nonBlank.describe("The grant request the signature approves."), nonce: z.string().regex(/^[0-9a-f]{64}$/).describe("The challenge nonce the human signed, as 64 hex digits."), signature: z.string().regex(/^[0-9a-f]+$/).describe("The human's signature over that challenge, in hex.") }),
  /** The signer orchd holds for this host, if any. */
  "grant-signer": z.undefined(),
  /** Set, change or turn off the signer. With one enrolled, it takes a `garm.signing` grant that signer signed. */
  "grant-signer-set": GOVERNANCE.extend({ to: z.enum(["orch", ...SIGNER_KINDS]).describe("The signer to set: orch itself, or one of the signer kinds."), key: ENROLLED_KEY.nullable() }),
  "queue-list": z.strictObject({ history: z.boolean().describe("Whether finished tasks are listed as well as pending ones.") }),
  "queue-cancel": QUEUE_TASK_REQUEST,
  "queue-edit": GOVERNANCE.extend({ target: nonBlank.describe("The queued task to edit, as the caller names it."), by: nonBlank.describe("Who edits the task."), text: nonBlank.describe("The task's new text.") }),
  "queue-take-on": GOVERNANCE.extend({ target: nonBlank.describe("The queued task to take on, as the caller names it."), taker: nonBlank.describe("The agent that takes the task on.") }),
  "queue-reap": QUEUE_TASK_REQUEST,
  "queue-intake": GOVERNANCE.extend({ by: nonBlank.describe("Who sets the intake."), agent: nonBlank.optional().describe("The agent the intake is set for, when one is named."), space: nonBlank.optional().describe("The space the intake is set for, when one is named."), close: z.boolean().describe("Whether the intake is closed (true) or opened (false).") }),
  clean: GOVERNANCE.extend({ all: z.boolean().describe("Whether the clean discards the work an orphan still holds."), worktreesIn: nonBlank.nullable().describe("The directory whose repository's orphan worktrees orchd cleans as well, or null to leave worktrees alone.") }),
  fleet: z.strictObject({ skipBackends: z.boolean().optional().describe("Whether the plexer backends are skipped when the fleet is read.") }).optional(),
  capacity: z.strictObject({ packRootId: z.string().optional().describe("The pack root whose capacity is read; absent reads every pack."), packSpace: z.string().optional().describe("Reads only the packs with members in this space; absent reads every pack.") }),
  runs: z.strictObject({ caller: CALLER, target: nonBlank.optional().describe("The agent whose runs are listed, when one is named."), limit: z.number().int().positive().optional().describe("The most runs to list.") }),
  run: z.strictObject({ dispatchId: nonBlank.describe("The id of the dispatch whose run is read.") }),
  "agent-status": z.strictObject({ target: nonBlank.describe("The agent whose status is read, as the caller names it.") }),
  "process-live": z.strictObject({ target: nonBlank.describe("The agent whose process is checked for liveness, as the caller names it.") }),
  "resolve-target": z.strictObject({ caller: CALLER, target: nonBlank.describe("The target to resolve to an agent, as the caller names it."), all: z.boolean().optional().describe("Whether the target resolves to every agent it matches."), crossSpace: z.boolean().optional().describe("Whether the target may resolve to an agent in another space.") }),
  self: z.strictObject({ caller: CALLER }),
  "resolve-lifecycle": z.strictObject({ caller: CALLER, target: nonBlank.describe("The agent whose lifecycle place is resolved, as the caller names it.") }),
  "close-targets": z.strictObject({ caller: CALLER, targets: z.array(nonBlank).describe("The agents to close, by target."), all: z.boolean().describe("Whether all of the caller's agents are closed, rather than the named targets.") }),
  /** The agents the caller holds an open lease on; `live` keeps only those not known dead. */
  "owned-agents": z.strictObject({ caller: CALLER, live: z.boolean().describe("Whether only the agents not known to be dead are kept.") }),
  orphans: z.strictObject({}),
  orchs: z.strictObject({ caller: CALLER }),
  /** Two leading orchs the human pairs, so each may list and message the other. */
  "orch-pair": ORCH_PAIR,
  /** Two paired leading orchs the human parts. */
  "orch-unpair": ORCH_PAIR,
  /** One mail the caller sent or received, by its id or the start of it. */
  "mail-text": z.strictObject({ caller: CALLER, code: nonBlank.describe("The id of the mail, or the start of it.") }),
  question: AGENT_NOTICE,
  "drop-question": z.strictObject({ agentId: nonBlank.describe("The id of the agent that asked the question."), questionId: nonBlank.describe("The id of the question to drop.") }),
  "await-answer": z.strictObject({ agentId: nonBlank.describe("The id of the agent that asked the question."), questionId: nonBlank.describe("The id of the question awaiting an answer."), waitMs: z.number().int().positive().describe("How long to wait for the answer, in milliseconds.") }),
  /** One long poll for a session: the first monitor lines its watch renders and the first deliveries
   *  to its agent, answered together, or none once `waitMs` passes. */
  "await-pushes": z.strictObject({
    watch: WATCH.optional(),
    attach: z.strictObject({ key: nonBlank.describe("The key of the agent whose deliveries are awaited.") }).optional().describe("The agent whose deliveries are awaited, when one is named."),
    waitMs: z.number().int().positive().describe("How long to wait, in milliseconds, before answering with none."),
  }),
  questions: z.strictObject({ caller: CALLER, all: z.boolean().optional().describe("Whether the questions of every agent are listed, not only the caller's.") }),
  ack: z.strictObject({ id: nonBlank.describe("The id of the notice to acknowledge.") }),
  "control-outcome": z.strictObject({
    id: nonBlank.describe("The id of the control request this outcome answers."),
    key: nonBlank.describe("The key of the agent the control was for."),
    command: nonBlank.describe("The control command that ran."),
    requested: z.strictObject({ model: z.string().describe("The model the control asked to set.") }).describe("The change the control asked for."),
    applied: z.strictObject({ model: z.string().describe("The model the control applied."), thinking: THINKING_LEVEL.optional() }).optional().describe("The change the control applied, when it applied one."),
    error: z.string().optional().describe("Why the control failed, when it did."),
  }),
  reload: z.undefined(),
  /** What orch's release channel points at, against the installed orch. */
  "update-check": z.undefined(),
  /** Install `version`, the release the human confirmed, then restart orchd on it. */
  update: GOVERNANCE.extend({ version: nonBlank.describe("The release version to install.") }),
  "register-session": SESSION_CLAIM,
  "claim-identity": SESSION_CLAIM.extend({ id: z.string().describe("The id of the identity the caller claims."), sessionToken: z.string().describe("The session token the caller presents.") }),
  /** Bind this connection to another host's orchd. Sent by `orch host serve` on this host,
   *  which reads the origin from its forced command and the token from this orchd. */
  "peer-hello": z.strictObject({ origin: HOST_ID, token: z.string().min(1).describe("The token this orchd gave for the link.") }),
} as const;

const PENDING_QUESTIONS_RESULT = z.strictObject({ questions: z.array(PENDING_QUESTION_VIEW).describe("The pending questions.") }).meta({ id: "QuestionsResult", description: "Pending questions for the caller or the asking host." });

export const RPC_RESULTS = {
  "daemon-status": z.strictObject({
    pid: z.number().describe("The daemon process identifier."),
    startedAt: z.string().describe("The time the daemon started."),
    uptimeSec: z.number().describe("The daemon uptime in seconds."),
    codeHash: z.string().describe("The hash of the running daemon code."),
    socket: z.string().describe("The daemon socket path."),
    tcpEndpoint: z.string().optional().describe("The daemon TCP endpoint, when one is configured."),
    subsystems: z.strictObject({ workLoop: SUBSYSTEM, livenessTick: SUBSYSTEM, settingsWatch: SUBSYSTEM }).describe("The subsystems value."),
    held: z.number().int().nonnegative().describe("How many agents' PTYs this orchd holds: each ends when orchd stops."),
  }),
  "subscribe-events": z.strictObject({ subscribed: z.literal(true).describe("Whether the event subscription was created."), place: EVENT_LOG_PLACE }),
  watch: z.strictObject({ watching: z.literal(true).describe("Whether the event watch was created."), place: EVENT_LOG_PLACE }),
  "environment-labels": PANE_LABELS.nullable(),
  "peer-view": PEER_VIEW,
  notify: OK,
  "report-status": OK,
  "report-result": OK,
  "report-prompt": OK,
  "report-harness-event": OK,
  "tool-gate": z.discriminatedUnion("ruling", [
    z.strictObject({ ruling: z.literal("run").describe("Discriminator: the call may run.") }).meta({ id: "ToolGateResultRun", description: "The tool call is allowed to run." }),
    z.strictObject({ ruling: z.literal("refuse").describe("Discriminator: the call is refused."), reason: z.string().describe("The reason the operation was refused.") }).meta({ id: "ToolGateResultRefuse", description: "The tool call is refused with a reason." }),
    /** The call runs `command` in place of its own, and may wait `lockWaitMs` for the lock first. */
    z.strictObject({ ruling: z.literal("lock").describe("Discriminator: the call runs a locked command."), command: z.string().describe("The shell command line."), lockWaitMs: z.number().describe("The time in milliseconds spent waiting for the command lock.") }).meta({ id: "ToolGateResultLock", description: "The tool call runs a command under the command lock." }),
  ]).meta({ id: "ToolGateResult", description: "The ruling orch gives on a tool call." }),
  "command-lock": z.discriminatedUnion("verdict", [
    z.strictObject({ verdict: z.literal("run").describe("Discriminator: the command may run."), patterns: z.array(z.string()).describe("The command patterns the lock protects.") }).meta({ id: "CommandLockResultRun", description: "The command may run under the lock." }),
    z.strictObject({ verdict: z.literal("wait").describe("Discriminator: the command waits for a lock."), pattern: z.string().describe("The command pattern."), holder: z.string().describe("The lock holder."), since: z.number().describe("The time the lock wait began.") }).meta({ id: "CommandLockResultWait", description: "The command waits for a lock held by another caller." }),
    z.strictObject({ verdict: z.literal("gave-up").describe("Discriminator: the command gave up waiting."), pattern: z.string().describe("The command pattern."), holder: z.string().describe("The lock holder."), waitedMs: z.number().describe("The time spent waiting for the lock in milliseconds.") }).meta({ id: "CommandLockResultGaveUp", description: "The command gave up waiting for a lock." }),
  ]).meta({ id: "CommandLockResult", description: "The result of requesting a command lock." }),
  "command-unlock": OK,
  enqueue: z.strictObject({ tasks: z.tuple([TASK.shape.task]).rest(TASK.shape.task).describe("The tasks added to the queue.") }),
  status: FLEET_STATUS,
  attach: z.strictObject({ attached: z.literal(true).describe("Whether the agent was attached."), open: z.number().describe("The number of open sessions.") }),
  dispatch: ACCEPTED,
  message: MESSAGE_SENT,
  /** `backend` is the environment the agent runs in where it was spawned: a held PTY when a
   *  peer asked, a detached process otherwise. */
  "spawn-headless": z.strictObject({ form: SPAWN_REGISTRATION.shape.form, key: z.string().describe("The agent key."), backend: BACKEND_ID, handle: z.string().describe("The handle value."), process: HOSTED_PROCESS }),
  "set-model": z.strictObject({ ok: z.literal(true).describe("Whether the operation succeeded."), applied: z.string().describe("The applied value.") }),
  lifecycle: LIFECYCLE_OUTCOME,
  "settings-reload": OK,
  "settings-read": z.strictObject({
    host: z.string().nullable().describe("The host name."),
    global: z.strictObject({ file: z.string().describe("The file path."), text: z.string().nullable().describe("The text.") }).describe("The global value."),
    project: z.strictObject({ directory: z.string().describe("The directory path."), file: z.string().describe("The file path."), text: z.string().nullable().describe("The text.") }).nullable().describe("The project value."),
  }),
  "settings-write": z.strictObject({ host: z.string().nullable().describe("The host name."), file: z.string().describe("The file path."), text: z.string().describe("The text."), rewrote: z.array(z.string()).describe("The settings keys that were rewritten.") }),
  "skills-install": z.strictObject({ host: z.string().nullable().describe("The host name."), placed: z.array(z.string()).describe("The skill paths that were installed.") }),
  "prompt-entries": z.strictObject({ host: z.string().nullable().describe("The host name."), file: z.strictObject({ kind: z.enum(["default", "named"]).describe("The kind value."), path: z.string().describe("The path.") }).describe("The file path."), entries: z.array(z.string()).describe("The prompt entries.") }),
  /** `error` is why a harness could not list its models; its `models` are then empty. */
  /** `suggested` is the model the harness launches on by default; `compaction` is whether it takes a compaction point. */
  "harness-catalogues": z.strictObject({ catalogues: z.array(z.strictObject({ id: ADAPTER_ID, models: z.array(HARNESS_MODEL).describe("The models offered by the harness."), suggested: z.string().nullable().describe("The suggested value."), compaction: z.boolean().describe("The compaction value."), signIn: z.string().nullable().describe("The sign in value."), error: z.string().nullable().describe("The error message.") }).meta({ id: "HarnessCatalogue", description: "What one harness offers: its models, the suggested one, whether it compacts, how to sign in, and the error when it could not be asked." })).describe("The model catalogues returned by each harness.") }),
  "catalogue-refresh": OK,
  /** The spec the model runs as, and whether a running session of the harness can change model. */
  "admit-model": z.strictObject({ model: z.string().describe("The admitted model."), takesModel: z.boolean().describe("Whether the running session can change models.") }),
  /** The harness files rewritten. */
  "harness-files-sync": z.strictObject({ written: z.array(z.string()).describe("The harness files that were written.") }),
  /** `changes` are the fixes applied, in order. */
  doctor: z.strictObject({ results: z.array(CHECK_FINDING).describe("The findings and changes reported by the doctor."), changes: z.array(z.string()).describe("The fixes applied, in order.") }),
  /** `lines` are what the probe found, one per binary, for the CLI to print. */
  "setup-prerequisites": z.strictObject({ lines: z.array(z.string()).describe("The probe output lines, one per binary."), missing: z.array(z.strictObject({ bin: z.string().describe("The bin value."), cmd: z.string().describe("The cmd value.") })).describe("The prerequisites that are missing."), skillDirs: z.array(z.string()).describe("The directories containing installed skills.") }),
  "setup-install": z.strictObject({ lines: z.array(z.string()).describe("The probe output lines, one per binary.") }),
  /** `gaps` are integrations expected and not installed; `smokeBlocker` is why a smoke cannot run here. */
  "setup-integrate": z.strictObject({ lines: z.array(z.string()).describe("The probe output lines, one per binary."), gaps: z.array(z.string()).describe("The expected integrations that are not installed."), smokeBlocker: z.string().nullable().describe("The reason the smoke test cannot run.") }),
  "notifier-probe": z.strictObject({ choices: z.array(NOTIFIER_CHOICE).describe("The notifier choices available on this machine.") }),
  "plexers-available": z.strictObject({ plexers: z.array(BACKEND_ID).describe("The plexers installed and usable on this machine."), recommended: z.array(BACKEND_ID).describe("The recommended plexers.") }),
  /** One entry per configured sink, named as `orch settings notify` names it. */
  "notify-test": z.strictObject({ results: z.array(z.strictObject({ sink: z.string().describe("The sink value."), ok: z.boolean().describe("Whether the sink took the test event.") }).meta({ id: "NotifySinkOutcome", description: "What one notification sink answered to a test event." })).describe("What each configured sink answered.") }),
  "clear-session": OK,
  abort: ABORTED,
  spawn: z.discriminatedUnion("outcome", [ENVIRONMENT_ANSWER, SPAWNED]).meta({ id: "SpawnResult", description: "The answer to a spawn request, whether refused or launched." }),
  "council-convene": z.discriminatedUnion("outcome", [
    ENVIRONMENT_ANSWER,
    z.strictObject({ outcome: z.literal("convened").describe("Discriminator: the council was convened."), directory: z.string().describe("The directory path."), scale: z.number().int().positive().describe("The scale value."), spawned: SPAWNED }).meta({ id: "CouncilConveneResultConvened", description: "The council was convened with its members launched." }),
  ]).meta({ id: "CouncilConveneResult", description: "The answer to a council convene request." }),
  "council-round": z.strictObject({
    round: z.number().int().positive().describe("The round value."),
    stop: COUNCIL_STOP,
    ...COUNCIL_SENT,
  }),
  "council-message": z.strictObject({
    round: z.number().int().positive().describe("The round value."),
    ...COUNCIL_SENT,

    finished: z.array(z.string()).describe("The members that had finished the round already, so the message did not go to them."),
  }),
  "council-close": z.strictObject({ closed: z.array(z.string()).describe("The number of agents closed.") }),
  "council-scores": z.strictObject({ name: z.string().describe("The name."), directory: z.string().describe("The directory path."), scale: z.number().int().positive().describe("The scale value."), stop: COUNCIL_STOP, stopped: z.string().nullable().describe("The stopped value."), closedAt: z.number().nullable().describe("The closed at value."), members: z.array(z.string()).describe("The council members."), reviews: z.array(COUNCIL_REVIEW).describe("The worktrees waiting for review.") }),
  /** The tab's tiling after the agent landed: each place, the name it shows, and its size. */
  tile: z.discriminatedUnion("outcome", [
    ENVIRONMENT_ANSWER,
    z.strictObject({
      outcome: z.literal("tiled").describe("Discriminator: the agent was tiled."),
      tab: z.string().describe("The tab value."),
      agent: SPAWNED_AGENT,
      harness: HARNESS_TRAITS,
      layout: z.array(z.strictObject({ handle: z.string().describe("The pane's plexer handle."), name: z.string().describe("The name of the agent the pane shows."), size: z.string().describe("The pane's size, as the plexer reports it.") }).meta({ id: "TabLayoutPlace", description: "One pane of a tab's layout: its handle, the agent it shows and its size." })).describe("The tab layout after the agent landed."),
    }).meta({ id: "TileResultTiled", description: "The agent was tiled into the tab." }),
  ]).meta({ id: "TileResult", description: "The answer to a tile request." }),
  /** `done` names the tab a rename, close or focus acted on, with its label before the act. */
  tab: z.discriminatedUnion("kind", [
    z.strictObject({ kind: z.literal("answer").describe("Discriminator: the tab operation was refused."), ...environmentAnswerFields("The reason the operation was refused.", "The text.") }).meta({ id: "TabResultAnswer", description: "The tab operation was refused with an answer." }),
    z.strictObject({ kind: z.literal("list").describe("Discriminator: the tabs were listed."), tabs: z.array(BACKEND_GROUP).describe("The tabs in the plexer.") }).meta({ id: "TabResultList", description: "The tabs in the plexer were listed." }),
    z.strictObject({ kind: z.literal("created").describe("Discriminator: a tab was created."), group: BACKEND_GROUP, rootHandle: z.string().describe("The root handle value.") }).meta({ id: "TabResultCreated", description: "A tab was created in the plexer." }),
    z.strictObject({ kind: z.literal("done").describe("Discriminator: the tab operation completed."), tab: z.strictObject({ id: z.string().describe("The identifier."), label: z.string().nullable().describe("The label value.") }).describe("The tab value.") }).meta({ id: "TabResultDone", description: "A tab operation completed on the named tab." }),
  ]).meta({ id: "TabResult", description: "The result of a tab operation." }),
  "agent-closed": z.strictObject({ outcome: SIGNAL_OUTCOME }),
  "adopt-agent": OK,
  detach: LEASE_RESULT.extend({ released: z.boolean().describe("The released value.") }),
  adopt: z.strictObject({ results: z.array(LEASE_RESULT.extend({ adopted: z.boolean().describe("Whether the agent was adopted.") }).meta({ id: "AdoptedAgent", description: "One agent an adopt named, and whether it was adopted." })).describe("One result for each agent named.") }),
  rename: LEASE_RESULT.extend(CHROME_OUTCOME.shape),
  reap: z.strictObject({ reaped: z.array(LEASE_RESULT).describe("The agents that were reaped.") }),
  "reap-candidates": z.strictObject({ candidates: z.array(REAP_CANDIDATE).describe("The agents that are candidates for reaping.") }),
  reclaim: OK,
  "set-handle": OK,
  spaces: z.strictObject({ spaces: z.array(SPACE_LISTING).describe("The spaces and their homes.") }),
  "space-focus": z.discriminatedUnion("outcome", [
    ENVIRONMENT_ANSWER,
    z.strictObject({ outcome: z.literal("focused").describe("Discriminator: the space was focused."), space: SPACE_ROW }).meta({ id: "SpaceFocusResultFocused", description: "The space was focused." }),
  ]).meta({ id: "SpaceFocusResult", description: "The answer to a space focus request." }),
  /** `home` says what became of the space's home in the caller's plexer. */
  "space-create": SPACE_ROW.extend({ home: SPACE_HOME_CREATE.describe("What happened to the space's home.") }),
  "space-rename": SPACE_ROW.extend({ previousName: z.string().describe("The previous name value."), home: SPACE_HOME_RENAME.describe("What happened to the space's home.") }),
  "space-delete": SPACE_ROW.extend({ home: SPACE_HOME_DELETE.describe("What happened to the space's home.") }),
  grants: z.strictObject({ requests: z.array(GRANT_REQUEST.extend({ host: z.string().nullable().describe("The host name.") }).meta({ id: "ListedGrantRequest", description: "A grant request as `grants` lists it: the request and the host it waits on, or null for this machine." })).describe("The grant requests."), unreachable: z.array(z.strictObject({ host: z.string().describe("The host name."), reason: z.string().describe("Why the host could not be asked.") }).meta({ id: "UnreachableGrantHost", description: "A linked host that did not answer for its grant requests, and why." })).describe("The hosts that could not be reached and why.") }),
  hosts: z.strictObject({ hosts: z.array(HOST_LINK_VIEW).describe("The linked hosts.") }),
  "host-check": HOST_LINK_VIEW,
  "host-forget": z.strictObject({ name: z.string().describe("The name.") }),
  /** `windows` says the host's ssh server announced itself as Windows OpenSSH. */
  "host-scan": z.strictObject({ keys: z.array(HOST_KEY).describe("The keys presented by the host."), windows: z.boolean().describe("The windows value.") }),
  "host-trust": OK,
  /** `where` and `command` are the step a person takes on the host to authorize the key by hand. */
  "host-key": z.strictObject({ publicKey: z.string().describe("The public key value."), where: z.string().describe("The where value."), command: z.string().describe("The shell command line.") }),
  "host-authorize": OK,
  "peer-alive": z.strictObject({ alive: z.array(z.boolean()).describe("Whether each requested process is alive.") }),
  "peer-drive": PEER_DRIVE_RESULT,
  "peer-read": AGENT_READING,
  "peer-questions": PENDING_QUESTIONS_RESULT,
  "peer-grants": z.strictObject({ requests: z.array(GRANT_REQUEST).describe("The grant requests.") }),
  "peer-grant": z.strictObject({ id: z.string().describe("The identifier."), expiresAt: z.number().nullable().describe("The expires at value.") }),
  "peer-status": PEER_FLEET_STATUS,
  /** `host` names the linked host the agent runs on; null when it runs here. */
  "agent-read": z.strictObject({ host: z.string().nullable().describe("The host name."), reading: AGENT_READING }),
  "agent-pane": PANE_OUTCOME,
  "agent-wait": WAITED,
  "end-streams": z.strictObject({ ended: z.number().int().nonnegative().describe("The ended value.") }),
  reviews: z.strictObject({ reviews: z.array(REVIEW_ITEM).describe("The worktrees waiting for review.") }),
  "agent-worktree": WORKTREE_ACTED,
  "peer-worktree": WORKTREE_ACTED,
  /** `host` names the linked host the agent runs on; null when it runs here. */
  "attach-screen": z.strictObject({ host: z.string().describe("The host name."), linked: z.boolean().describe("The linked value.") }),
  "peer-attach-screen": OK,
  "screen-input": OK,
  "screen-resize": OK,
  "screen-detach": OK,
  grant: z.strictObject({ id: z.string().describe("The identifier."), decision: GRANT_DECISION, expiresAt: z.number().nullable().describe("The expires at value.") }),
  "grant-challenge": z.strictObject({ id: z.string().describe("The identifier."), nonce: z.string().describe("The nonce value."), action: z.strictObject({ kind: z.string().describe("The kind value."), params: z.record(z.string(), z.string()).describe("The params value.") }).describe("The action value."), expiresAt: z.number().describe("The expires at value."), signer: SIGNER_VIEW }),
  "grant-signed": z.strictObject({ id: z.string().describe("The identifier."), expiresAt: z.number().describe("The expires at value.") }),
  "grant-test": z.discriminatedUnion("state", [
    z.strictObject({ state: z.literal("asked").describe("Discriminator: a grant test was asked."), requestId: z.string().describe("The request id value."), test: z.string().describe("The test value."), signer: SIGNER_KIND }).meta({ id: "GrantTestResultAsked", description: "A grant test request was created." }),
    z.strictObject({ state: z.literal("used").describe("Discriminator: a grant test was used."), accepted: z.boolean().describe("The accepted value.") }).meta({ id: "GrantTestResultUsed", description: "A grant test approval was used." }),
  ]).meta({ id: "GrantTestResult", description: "The result of a grant test operation." }),
  /** null: the human has not chosen, and no grant is approved. */
  "grant-signer": z.strictObject({ signing: SIGNING_VIEW.nullable() }),
  "grant-signer-set": z.discriminatedUnion("state", [
    z.strictObject({ state: z.literal("needs-approval").describe("Discriminator: signer setup needs approval."), requestId: z.string().describe("The request id value.") }).meta({ id: "GrantSignerSetResultNeedsApproval", description: "Signer setup requires an approval request." }),
    z.strictObject({ state: z.literal("ready").describe("Discriminator: the signer is ready to set."), keyName: z.string().describe("The key name value.") }).meta({ id: "GrantSignerSetResultReady", description: "The signer is ready to be set using the named key." }),
    z.strictObject({ state: z.literal("set").describe("Discriminator: the signer was set."), signing: SIGNING_VIEW }).meta({ id: "GrantSignerSetResultSet", description: "The signer was set." }),
  ]).meta({ id: "GrantSignerSetResult", description: "The result of setting the grant signer." }),
  "queue-list": z.strictObject({ tasks: z.array(TASK_REC).describe("The queued tasks.") }),
  "queue-cancel": TASK,
  "queue-edit": TASK,
  "queue-take-on": TASK,
  "queue-reap": OK,
  "queue-intake": z.strictObject({ intakes: z.array(PACK_INTAKE_REC).describe("The queue intakes.") }),
  clean: z.strictObject({ malformed: z.array(z.string()).describe("The malformed orphan records."), closed: z.number().describe("The agents that were closed."), reaped: z.array(z.string()).describe("The agents that were reaped."), removed: z.array(z.string()).describe("The paths removed during cleanup."), liveHolders: z.array(z.string()).describe("The agents that still hold a lease."), worktrees: WORKTREES_CLEANED.nullable() }),
  fleet: z.strictObject({ views: z.array(AGENT_VIEW).describe("The agent views."), presence: z.array(PRESENCE_ENTRY).describe("The agent presence entries."), entities: z.array(ENTITY).describe("The entities in the fleet.") }),
  capacity: FLEET_CAPACITY,
  runs: z.strictObject({ runs: z.array(RUN_RECORD).describe("The dispatch runs.") }),
  run: z.strictObject({ run: RUN_RECORD.nullable() }),
  "agent-status": z.strictObject({ status: AGENT_STATUS_ROW.nullable() }),
  "process-live": z.strictObject({ live: z.boolean().describe("Whether the process is alive.") }),
  "resolve-target": z.strictObject({ entity: ENTITY, view: AGENT_VIEW.nullable(), holder: z.string().nullable().describe("The lock holder."), callerOwns: z.boolean().describe("Whether the caller owns the agent.") }),
  self: z.strictObject({ id: z.string().nullable().describe("The identifier."), kind: CALLER_KIND, space: z.string().nullable().describe("The space value."), view: AGENT_VIEW.nullable(), depth: z.number().int().nonnegative().describe("The identity depth."), stored: STORED_IDENTITY.nullable() }).meta({ id: "SelfResult", description: "Who orchd resolved the caller to: its id, kind, space, view, depth and stored identity." }),
  "resolve-lifecycle": z.strictObject({ entity: ENTITY, key: z.string().describe("The agent key."), view: AGENT_VIEW.nullable(), place: LIFECYCLE_PLACE, holder: z.string().nullable().describe("The lock holder."), callerOwns: z.boolean().describe("Whether the caller owns the agent.") }),
  "close-targets": z.strictObject({ targets: z.array(CLOSE_TARGET).describe("The resolved agents to close."), refusal: z.string().nullable().describe("The reason the operation was refused.") }),
  "owned-agents": z.strictObject({ keys: z.array(z.string()).describe("The keys presented by the host.") }),
  orphans: z.strictObject({ agents: z.array(ORPHAN).describe("The orphan agents.") }),
  orchs: z.strictObject({ orchs: z.array(PEER_ORCH).describe("The paired orchs.") }),
  "orch-pair": OK,
  "orch-unpair": OK,
  "mail-text": z.strictObject({ id: z.string().describe("The identifier."), text: z.string().describe("The text.") }),
  question: OK,
  "drop-question": OK,
  "await-answer": z.discriminatedUnion("state", [
    z.strictObject({ state: z.literal("answered").describe("Discriminator: the question was answered."), answer: z.string().describe("The answer value."), optionId: z.string().nullable().describe("The option id value.") }).meta({ id: "AwaitAnswerResultAnswered", description: "The question was answered." }),
    z.strictObject({ state: z.literal("dropped").describe("Discriminator: the question was dropped.") }).meta({ id: "AwaitAnswerResultDropped", description: "The question was dropped before it was answered." }),
    z.strictObject({ state: z.literal("pending").describe("Discriminator: no answer arrived before the wait ended.") }).meta({ id: "AwaitAnswerResultPending", description: "The question had no answer before the wait ended." }),
  ]).meta({ id: "AwaitAnswerResult", description: "The result of waiting for an answer to a question." }),
  /** `place` is where the watch stands now, null without a watch. A watch whose place the log no
   *  longer holds goes on from the current place. */
  "await-pushes": z.strictObject({
    place: EVENT_LOG_PLACE.nullable(),
    deliveries: z.array(BRIDGE_DELIVERY).describe("The deliveries to the agent."),
    monitor: z.array(MONITOR_ENTRY).describe("The monitor entries rendered for the watch."),
  }),
  ack: OK,
  "control-outcome": OK,
  reload: OK,
  "update-check": z.strictObject({ name: z.string().describe("The name."), installed: z.string().describe("The installed version."), latest: z.string().describe("The latest available version."), channel: z.string().describe("The release channel."), newer: z.boolean().describe("Whether a newer version is available.") }),
  update: z.strictObject({ installed: z.string().describe("The installed version."), updated: z.boolean().describe("Whether the update was installed.") }),
  questions: PENDING_QUESTIONS_RESULT,
  "register-session": registerSessionResponse,
  "claim-identity": z.strictObject({ id: z.string().describe("The identifier.") }),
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
  | "dispatch" | "message" | "set-model" | "lifecycle" | "clear-session" | "abort" | "spawn-headless" | "spawn" | "tile" | "tab" | "council-convene" | "council-round" | "council-message" | "council-close"
  | "agent-closed" | "agent-pane" | "agent-worktree" | "adopt-agent" | "detach" | "adopt" | "rename" | "reap" | "reap-candidates" | "reclaim" | "set-handle"
  | "space-create" | "space-rename" | "space-delete" | "grant" | "grant-challenge" | "grant-signed" | "grant-test" | "grant-signer-set" | "update"
  | "queue-cancel" | "queue-edit" | "queue-take-on" | "queue-reap" | "queue-intake" | "clean" | "settings-read" | "settings-write" | "skills-install" | "prompt-entries";

/** Methods that say who is on the other end of a connection. */
export type IdentityMethod = "register-session" | "claim-identity" | "peer-hello";

/** Methods the RPC server answers itself, because what they hold or decide belongs to the
 *  connection, not to a handler: identity, a watch, and the long poll for pushes. */
export type ConnectionMethod = IdentityMethod | "watch" | "await-pushes";

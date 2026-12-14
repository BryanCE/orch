import { AGENT_STATE, CHROME_STATE, FORM_ID, PANE_ANSWER_REASON, SIGNAL_OUTCOME, ZOOM_MODE } from "../enums.ts";
import { WORKER_REQUEST } from "./caller.ts";
import { ACCEPTED, MESSAGE_SENT } from "./machine.ts";
import { LEASE_RESULT, RELAUNCH, SPAWN_AGENT, STARTUP_SIGNAL } from "./spawn.ts";
import { nonBlank, variant, union, positiveInt } from "./text.ts";
import { z } from "zod";

export const TAB_ACTION = union("kind", { id: "TabAction", description: "What `orch tab` does to a tab of the caller's plexer. `new` opens one in the named space's home, else beside the caller." }, [
  variant("list", "Discriminator: the tab action is list.", { all: z.boolean().describe("Whether to list the tabs of every space, not only the caller's.") }).describe("Lists tabs in the caller's space or every space."),
  variant("new", "Discriminator: the tab action is new.", { label: z.string().nullable().describe("The label for the new tab, or null when none is named."), cwd: nonBlank.describe("The directory the new tab opens in."), space: nonBlank.nullable().describe("The orch space whose home the new tab opens in, or null to open it beside the caller.") }).describe("Opens a new tab in the selected space or beside the caller."),
  z.strictObject({ kind: z.literal("rename").describe("Discriminator: the tab action is rename."), target: nonBlank.describe("The tab to rename."), label: nonBlank.describe("The new label for the tab.") }).describe("Renames a tab to the given label."),
  z.strictObject({ kind: z.literal("close").describe("Discriminator: the tab action is close."), target: nonBlank.describe("The tab to close.") }).describe("Closes the selected tab."),
  z.strictObject({ kind: z.literal("focus").describe("Discriminator: the tab action is focus."), target: nonBlank.describe("The tab to focus.") }).describe("Focuses the selected tab."),
]);

export type TabAction = z.infer<typeof TAB_ACTION>;


export const CHROME_OUTCOME = z.strictObject({ chrome: CHROME_STATE, chromeError: z.string().nullable().describe("The reason the border relabel failed, or null when no relabel failed.") });

export type ChromeOutcome = z.infer<typeof CHROME_OUTCOME>;

export const LIFECYCLE_PLACE = union("kind", { id: "LifecyclePlace", description: "Where a resolved agent runs. `here`: this machine, with the plexer and handle its pane is addressed by. `host`: a linked host, named; only that host's orchd acts on it." }, [
  variant("here", "Discriminator: the place is this machine.", { plexer: z.string().nullable().describe("The plexer the agent's pane is addressed by, or null when it has none."), handle: z.string().describe("The handle the agent's pane is addressed by on that plexer.") }).describe("An agent runs on this machine, with its pane address."),
  variant("host", "Discriminator: the place is a linked host.", { host: z.string().describe("The name of the linked host that runs the agent.") }).describe("An agent runs on the named linked host."),
]);

export type LifecyclePlace = z.infer<typeof LIFECYCLE_PLACE>;

export const SCREEN_SIZE = z.strictObject({ cols: positiveInt.describe("The width of the screen, in columns."), rows: positiveInt.describe("The height of the screen, in rows.") });


export const ABORTED = union("outcome", { id: "Aborted", description: "What an abort did: the turn cancelled, or why abort does not apply to that agent." }, [
  z.strictObject({ outcome: z.literal("aborted").describe("Discriminator: the outcome is aborted.") }).describe("The turn was aborted."),
  z.strictObject({ outcome: z.literal("answer").describe("Discriminator: the outcome is an answer."), reason: PANE_ANSWER_REASON, text: z.string().describe("The message explaining why abort does not apply to the agent.") }).describe("Abort does not apply, with its reason and explanation."),
]);

export const PANE_ANSWER = variant("answer", "Selects the answer kind.", { reason: PANE_ANSWER_REASON, text: z.string().describe("The message explaining why the pane verb does not apply to the agent.") }).meta({ id: "PaneAnswer", description: "Why a pane verb does not apply to an agent." });

export const PANE_ACTION = union("kind", { id: "PaneAction", description: "What a pane verb does to the pane an agent sits in, where the agent runs. `move` to a null tab opens a new one; a null split lets the tiling planner pick. `group` only reads which group the pane is in." }, [
  variant("keys", "Selects the keys action.", { keys: z.array(nonBlank).min(1).describe("The keys to send to the pane, at least one.") }).describe("Sends keys to the pane."),
  variant("focus", "Selects the focus action.", {}).describe("Brings the pane into focus."),
  variant("zoom", "Selects the zoom action.", { mode: ZOOM_MODE.describe("Whether to zoom the pane on, off, or toggle its zoom.") }).describe("Zooms the pane on or off, or toggles its zoom."),
  variant("label", "Selects the label action.", { label: nonBlank.describe("The new label for the pane.") }).describe("Gives the pane a new label."),
  variant("move", "Selects the move action.", { tab: nonBlank.nullable().describe("The tab to move the pane to, or null to open a new tab."), split: z.enum(["down", "right"]).nullable().describe("The direction of the split the pane is placed by, or null to let the tiling planner pick."), label: z.string().nullable().describe("The label for the pane after the move, or null when none is named.") }).describe("Moves the pane to a tab, or to a new one."),
  variant("group", "Selects the group action.", {}).describe("Reads which group the pane is in."),
]);

export type PaneAction = z.infer<typeof PANE_ACTION>;

export const PANE_OUTCOME = union("kind", { id: "PaneOutcome", description: "A pane verb done: the pane's handle and the group it is in after it, or why it did not apply." }, [
  z.strictObject({ kind: z.literal("done").describe("Selects the done outcome."), handle: z.string().describe("The handle of the pane after the verb."), group: z.string().nullable().describe("The group the pane is in after the verb, or null when it is in none.") }).describe("The pane verb was done: the pane's handle and its group after it."),
  PANE_ANSWER,
]);

export type PaneOutcome = z.infer<typeof PANE_OUTCOME>;

export const LIFECYCLE_REQUEST = union("verb", { id: "LifecycleRequest", description: "A harness relaunch in place: `reload` has the harness reload itself; `restart` quits it and launches it again, on another harness or model when one is named. The orchd where the agent runs plans the launch with its own settings." }, [
  z.strictObject({ verb: z.literal("reload").describe("Selects the reload verb.") }).describe("The harness reloads itself in place."),
  z.strictObject({ verb: z.literal("restart").describe("Selects the restart verb."), harness: nonBlank.nullable().describe("The harness to relaunch the agent on, or null when none is named."), model: nonBlank.nullable().describe("The model to relaunch the agent on, or null when none is named."), thinking: nonBlank.nullable().describe("The thinking level to relaunch the agent with, or null when none is named."), form: FORM_ID.nullable() }).describe("The harness quits and launches again, on another harness or model when one is named."),
]);

export type LifecycleRequest = z.infer<typeof LIFECYCLE_REQUEST>;

export const LIFECYCLE_OUTCOME = z.strictObject({ ok: z.boolean().describe("Whether the reload or restart went through."), reason: z.string().nullable().describe("Why the reload or restart failed, or null when it did not fail."), command: z.string().nullable().describe("The command a restart launched, or null when none was launched."), relaunched: RELAUNCH.nullable(), bridge: z.boolean().describe("Whether a bridge came back and reported after the relaunch."), form: FORM_ID.nullable() }).meta({ id: "LifecycleOutcome", description: "How a reload or restart went: why not when it failed; the command a restart launched, and the harness and tuning the agent's store moved it onto, once it got that far; `bridge` when a bridge came back and reported; `form` the form the agent runs in now." });

export type LifecycleOutcome = z.infer<typeof LIFECYCLE_OUTCOME>;

export const WAIT_UNTIL = union("kind", { id: "WaitUntil", description: "What a held wait on an agent waits for: its state, its coming up, a stored result, or its row existing." }, [
  z.strictObject({ kind: z.literal("state").describe("Discriminator: the wait is for a state."), status: AGENT_STATE.describe("The state the agent must report.") }).describe("Waits for the agent to report the given state."),
  z.strictObject({ kind: z.literal("up").describe("Discriminator: the wait is for the agent to come up."), startup: STARTUP_SIGNAL.describe("The harness's start-up signal: bridge for its link attaching, or start for the status its hooks report on start.") }).describe("Waits for the agent to come up as reported by its harness."),
  variant("result", "Discriminator: the wait is for a stored result.", {}).describe("Waits for a result of the agent to be stored."),
  variant("registered", "Discriminator: the wait is for the agent to be registered.", {}).describe("Waits for the agent's row to exist."),
]);

export type WaitUntil = z.infer<typeof WAIT_UNTIL>;

export const WAITED = z.strictObject({ reached: z.boolean().describe("Whether the agent reached the state the wait asked for in time."), state: AGENT_STATE.nullable() }).meta({ id: "Waited", description: "Whether an agent reached the state a wait asked for in time, and the state it was last in." });

/** A drive or kill verb a linked host's orchd asks this one to do on an agent it asked this
 *  host to run. The asking orchd already ruled on it (lease gate, close authority); `actor` is
 *  the agent it resolved the caller to, or null for one with no row, kept for this host's records. */
const PEER_DRIVE_TARGET = z.strictObject({ key: nonBlank.describe("The key of the agent the drive acts on."), actor: z.string().min(1).nullable().describe("The agent the asking orchd resolved the caller to, or null when the caller has no row.") });

export const PEER_DRIVE = union("action", { id: "PeerDrive", description: "One drive or kill verb that a linked host's orchd asks this orchd to do on an agent this host runs." }, [
  PEER_DRIVE_TARGET.extend({ action: z.literal("dispatch").describe("Selects the dispatch action."), text: nonBlank.describe("The text to dispatch to the agent."), worker: WORKER_REQUEST.optional() }).describe("Dispatches text to the agent."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("message").describe("Selects the message action."), text: nonBlank.describe("The message text, without its header."), from: nonBlank.describe("The id of the agent that sent it."), sender: nonBlank.describe("The sender's name."), down: z.boolean().describe("Whether it goes down the tree, so it answers a pending question."), questionId: nonBlank.nullable().describe("The question it must answer, or null.") }).describe("Delivers a message to the agent."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("model").describe("Selects the model action."), model: nonBlank.describe("The model to switch the agent to.") }).describe("Switches the agent's model."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("lifecycle").describe("Selects the lifecycle action."), request: LIFECYCLE_REQUEST }).describe("Reloads or restarts the agent's harness."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("clear").describe("Selects the clear action.") }).describe("Clears the agent's context."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("rename").describe("Selects the rename action."), name: nonBlank.describe("The new name for the agent.") }).describe("Renames the agent."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("abort").describe("Selects the abort action.") }).describe("Aborts the agent's turn."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("close").describe("Selects the close action.") }).describe("Closes the agent."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("reap").describe("Selects the reap action.") }).describe("Reaps the agent."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("pane").describe("Selects the pane action."), pane: PANE_ACTION }).describe("Does a pane verb to the agent's pane."),
  PEER_DRIVE_TARGET.extend({ action: z.literal("wait").describe("Selects the wait action."), until: WAIT_UNTIL.describe("What the wait holds for."), timeoutMs: positiveInt.describe("How long to wait for it, in milliseconds.") }).describe("Holds until the agent reaches what the wait names, or its time runs out."),
]);

export type PeerDrive = z.infer<typeof PEER_DRIVE>;

export const PEER_DRIVE_RESULT = union("action", { id: "PeerDriveResult", description: "The far orchd's answer to a peer drive, in the shape the near verb answers its own caller." }, [
  ACCEPTED.extend({ action: z.literal("dispatch").describe("Selects the dispatch answer.") }).describe("The dispatch was accepted."),
  MESSAGE_SENT.extend({ action: z.literal("message").describe("Selects the message answer.") }).describe("The message was sent."),
  z.strictObject({ action: z.literal("model").describe("Selects the model answer."), ok: z.literal(true).describe("Always true."), applied: z.string().describe("The model the agent runs on after the change.") }).describe("The agent's model was switched."),
  LIFECYCLE_OUTCOME.extend({ action: z.literal("lifecycle").describe("Selects the lifecycle answer.") }).describe("What the reload or restart did."),
  z.strictObject({ action: z.literal("clear").describe("Selects the clear answer."), ok: z.literal(true).describe("Always true.") }).describe("The agent's context was cleared."),
  CHROME_OUTCOME.extend({ action: z.literal("rename").describe("Selects the rename answer.") }).describe("What the rename did."),
  z.strictObject({ action: z.literal("abort").describe("Selects the abort answer."), aborted: ABORTED }).describe("What the abort did."),
  z.strictObject({ action: z.literal("close").describe("Selects the close answer."), outcome: SIGNAL_OUTCOME }).describe("What the close signal did."),
  z.strictObject({ action: z.literal("reap").describe("Selects the reap answer."), reaped: z.array(LEASE_RESULT).describe("The agents reaped, one result each.") }).describe("The agents the reap took."),
  z.strictObject({ action: z.literal("pane").describe("Selects the pane answer."), outcome: PANE_OUTCOME }).describe("What the pane verb did."),
  WAITED.extend({ action: z.literal("wait").describe("Selects the wait answer.") }).describe("Whether the agent reached what the wait named."),
]);

export type PeerDriveResult = z.infer<typeof PEER_DRIVE_RESULT>;

export const SCREEN_REQUEST = z.strictObject({ key: nonBlank.describe("The key of the agent whose screen is wanted."), ...SCREEN_SIZE.shape }).meta({ id: "ScreenRequest", description: "A screen of one agent, at a size." });

export const TILE_AGENT = SPAWN_AGENT.omit({ prompt: true, readOnly: true }).meta({ id: "TileAgent", description: "An agent's launch settings when it is placed in an existing tab." });

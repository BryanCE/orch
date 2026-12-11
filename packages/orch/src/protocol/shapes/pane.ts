import { AGENT_STATE, FORM_ID, SIGNAL_OUTCOME } from "../enums.ts";
import { WORKER_REQUEST } from "./caller.ts";
import { ACCEPTED } from "./machine.ts";
import { LEASE_RESULT, RELAUNCH, SPAWN_AGENT } from "./spawn.ts";
import { nonBlank } from "./text.ts";
import { z } from "zod";

/** What `orch tab` does to a tab of the caller's plexer. `new` opens one in the named space's
 *  home, else beside the caller. */
export const TAB_ACTION = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("list"), all: z.boolean() }),
  z.object({ kind: z.literal("new"), label: z.string().nullable(), cwd: nonBlank, space: nonBlank.nullable() }),
  z.object({ kind: z.literal("rename"), target: nonBlank, label: nonBlank }),
  z.object({ kind: z.literal("close"), target: nonBlank }),
  z.object({ kind: z.literal("focus"), target: nonBlank }),
]).meta({ id: "TabAction" });

export type TabAction = z.infer<typeof TAB_ACTION>;

/** What a rename did to the pane showing the agent, apart from the name orch records: the
 *  border relabelled, no border to relabel, or a relabel that failed and why. */
const CHROME_STATE = z.enum(["renamed", "none", "failed"]).meta({ id: "ChromeState" });

export const CHROME_OUTCOME = z.object({ chrome: CHROME_STATE, chromeError: z.string().nullable() });

export type ChromeOutcome = z.infer<typeof CHROME_OUTCOME>;

/** Where a resolved agent runs. `here`: this machine, with the plexer and handle its pane is
 *  addressed by. `host`: a linked host, named; only that host's orchd acts on it. */
export const LIFECYCLE_PLACE = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("here"), plexer: z.string().nullable(), handle: z.string() }),
  z.object({ kind: z.literal("host"), host: z.string() }),
]).meta({ id: "LifecyclePlace" });

export type LifecyclePlace = z.infer<typeof LIFECYCLE_PLACE>;

export const SCREEN_SIZE = z.object({ cols: z.number().int().positive(), rows: z.number().int().positive() });

/** Why a pane verb does not apply: the agent has no pane, or its environment holds no role for it. */
const PANE_ANSWER_REASON = z.enum(["no-pane", "no-environment-role"]).meta({ id: "PaneAnswerReason" });

/** What an abort did: the turn cancelled, or why abort does not apply to that agent. */
export const ABORTED = z.discriminatedUnion("outcome", [
  z.object({ outcome: z.literal("aborted") }),
  z.object({ outcome: z.literal("answer"), reason: PANE_ANSWER_REASON, text: z.string() }),
]).meta({ id: "Aborted" });

/** Why a pane verb does not apply to an agent. */
export const PANE_ANSWER = z.object({ kind: z.literal("answer"), reason: PANE_ANSWER_REASON, text: z.string() }).meta({ id: "PaneAnswer" });

/** What a pane verb does to the pane an agent sits in, where the agent runs. `move` to a null
 *  tab opens a new one; a null split lets the tiling planner pick. `group` only reads which
 *  group the pane is in. */
export const PANE_ACTION = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("keys"), keys: z.array(nonBlank).min(1) }),
  z.object({ kind: z.literal("focus") }),
  z.object({ kind: z.literal("zoom"), mode: z.enum(["on", "off", "toggle"]) }),
  z.object({ kind: z.literal("label"), label: nonBlank }),
  z.object({ kind: z.literal("move"), tab: nonBlank.nullable(), split: z.enum(["down", "right"]).nullable(), label: z.string().nullable() }),
  z.object({ kind: z.literal("group") }),
]).meta({ id: "PaneAction" });

export type PaneAction = z.infer<typeof PANE_ACTION>;

/** A pane verb done: the pane's handle and the group it is in after it, or why it did not apply. */
export const PANE_OUTCOME = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("done"), handle: z.string(), group: z.string().nullable() }),
  PANE_ANSWER,
]).meta({ id: "PaneOutcome" });

export type PaneOutcome = z.infer<typeof PANE_OUTCOME>;

/** A harness relaunch in place: `reload` has the harness reload itself; `restart` quits it and
 *  launches it again, on another harness or model when one is named. The orchd where the
 *  agent runs plans the launch with its own settings. */
export const LIFECYCLE_REQUEST = z.discriminatedUnion("verb", [
  z.object({ verb: z.literal("reload") }),
  z.object({ verb: z.literal("restart"), harness: nonBlank.nullable(), model: nonBlank.nullable(), thinking: nonBlank.nullable(), form: FORM_ID.nullable() }),
]).meta({ id: "LifecycleRequest" });

export type LifecycleRequest = z.infer<typeof LIFECYCLE_REQUEST>;

/** How a reload or restart went: why not when it failed; the command a restart launched, and the
 *  harness and tuning the agent's store moved it onto, once it got that far; `bridge` when a
 *  bridge came back and reported; `form` the form the agent runs in now. */
export const LIFECYCLE_OUTCOME = z.object({ ok: z.boolean(), reason: z.string().nullable(), command: z.string().nullable(), relaunched: RELAUNCH.nullable(), bridge: z.boolean(), form: FORM_ID.nullable() }).meta({ id: "LifecycleOutcome" });

export type LifecycleOutcome = z.infer<typeof LIFECYCLE_OUTCOME>;

/** Whether an agent reached the state a wait asked for in time, and the state it was last in. */
export const WAITED = z.object({ reached: z.boolean(), state: AGENT_STATE.nullable() }).meta({ id: "Waited" });

/** A drive or kill verb a linked host's orchd asks this one to do on an agent it asked this
 *  host to run. The asking orchd already ruled on it (lease gate, close authority); `actor` is
 *  the agent it resolved the caller to, or null for one with no row, kept for this host's records. */
const PEER_DRIVE_TARGET = z.object({ key: nonBlank, actor: z.string().min(1).nullable() });

export const PEER_DRIVE = z.discriminatedUnion("action", [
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
]).meta({ id: "PeerDrive" });

export type PeerDrive = z.infer<typeof PEER_DRIVE>;

/** The far orchd's answer to a peer drive, in the shape the near verb answers its own caller. */
export const PEER_DRIVE_RESULT = z.discriminatedUnion("action", [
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
]).meta({ id: "PeerDriveResult" });

export type PeerDriveResult = z.infer<typeof PEER_DRIVE_RESULT>;

/** A screen of one agent, at a size. */
export const SCREEN_REQUEST = z.object({ key: nonBlank, ...SCREEN_SIZE.shape }).meta({ id: "ScreenRequest" });

/** An agent's launch settings when it is placed in an existing tab. */
export const TILE_AGENT = SPAWN_AGENT.omit({ prompt: true, readOnly: true }).meta({ id: "TileAgent" });

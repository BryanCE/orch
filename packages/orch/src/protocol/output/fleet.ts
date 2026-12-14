import { z } from "zod";
import { DELIVERY_ACK, PANE_ANSWER_REASON, SPACE_HOME_CREATE, SPACE_HOME_DELETE, SPACE_HOME_RENAME, ZOOM_MODE } from "../enums.ts";
import { HOST_LINK_VIEW } from "../shapes/host.ts";
import { TASK_REC } from "../shapes/queue.ts";
import { BACKEND_GROUP } from "../shapes/spawn.ts";
import { SPACE_ROW } from "../shapes/fleet.ts";

export const SPAWN_CREATED_AGENT = z.strictObject({
  key: z.string().describe("The key that identifies the agent."),
  handle: z.string().describe("The handle of the agent's place."),
  name: z.string().describe("The name of the agent."),
  cwd: z.string().describe("The working directory of the agent."),
  branch: z.string().nullable().describe("The agent's branch, or null when it has none."),
}).meta({ id: "SpawnCreatedAgent", description: "One agent named in the spawn output." });

const SPAWN_PLACED_OUTPUT = z.strictObject({
  backend: z.string().describe("The backend the fleet launched in."),
  tab: z.string().nullable().describe("The tab the fleet launched in, or null when none."),
  agents: z.array(SPAWN_CREATED_AGENT).describe("The agents launched."),
  requested: z.number().describe("The number of agents requested."),
  created: z.number().describe("The number of agents created."),
  registered: z.number().nullable().describe("The number of agents confirmed registered, or null when unknown."),
  warnings: z.array(z.string()).describe("The warnings from pinning models."),
  dispatches: z.array(z.strictObject({
    name: z.string().describe("The name of the agent receiving the dispatch."),
    key: z.string().describe("The key that identifies the agent."),
    id: z.string().describe("The dispatch identifier."),
    ack: DELIVERY_ACK.describe("The delivery acknowledgement."),
  }).meta({ id: "SpawnDispatchOutput", description: "One prompt dispatch made during spawn." })).describe("The prompt dispatches made during spawn."),
  daemon: z.string().describe("Whether the daemon control plane is available."),
}).meta({ id: "SpawnPlaced", description: "The result of a placed spawn." });

export const SPAWN_REMOTE_OUTPUT = z.strictObject({
  backend: z.string().describe("The backend the fleet launched in."),
  host: z.string().describe("The host running the agents."),
  agents: z.array(SPAWN_CREATED_AGENT).describe("The agents launched."),
  panes: z.array(z.strictObject({ key: z.string().describe("The agent key."), handle: z.string().describe("The pane handle.") }).meta({ id: "SpawnPaneOutput", description: "A local pane showing an agent on the remote host." })).describe("Local panes showing agents on the host."),
  requested: z.number().describe("The number of agents requested."),
  created: z.number().describe("The number of agents created."),
  registered: z.null().describe("Remote agent registration is not confirmed locally."),
}).meta({ id: "SpawnRemote", description: "The result of a spawn on a linked host." });

export const SPAWN_HEADLESS_OUTPUT = z.strictObject({
  backend: z.string().describe("The backend the fleet launched in."),
  agents: z.array(SPAWN_CREATED_AGENT).describe("The agents launched."),
  requested: z.number().describe("The number of agents requested."),
  created: z.number().describe("The number of agents created."),
  registered: z.number().nullable().describe("The number of agents confirmed registered, or null when unknown."),
}).meta({ id: "SpawnHeadless", description: "The result of a headless spawn on this host." });

export const SPAWN_OUTPUT = z.union([SPAWN_PLACED_OUTPUT, SPAWN_REMOTE_OUTPUT, SPAWN_HEADLESS_OUTPUT]).meta({ id: "SpawnOutput", description: "The result of a spawn, placed, remote or headless." });

export const PANE_LIST_ROW = z.strictObject({
  key: z.string().describe("The key that identifies the pane entity."),
  paneId: z.string().nullable().describe("The pane id, or null when none."),
  name: z.string().nullable().describe("The entity name, or null when none."),
  tab: z.string().nullable().describe("The tab label, or null when none."),
  agent: z.string().nullable().describe("The agent name, or null when none."),
  focused: z.boolean().describe("Whether the pane is focused."),
  state: z.string().nullable().describe("The backend or presence state, or null when unknown."),
  backendStatus: z.string().nullable().describe("The backend-reported status, or null when unknown."),
  sessionPath: z.string().nullable().describe("The session path, or null when none."),
  presenceOnly: z.boolean().describe("Whether the entity is known only from presence."),
  space: z.string().nullable().describe("The space id, or null when none."),
  spaceName: z.string().nullable().describe("The space name, or null when none."),
}).meta({ id: "PaneListRow", description: "One pane as the pane list presents it." });

export const PANE_LIST_OUTPUT = z.array(PANE_LIST_ROW).meta({ id: "PaneListOutput", description: "The panes visible to the caller." });
export const PANE_ANSWER_OUTPUT = z.strictObject({ outcome: z.literal("answer").describe("The verb returned an answer instead of acting."), reason: PANE_ANSWER_REASON.describe("Why the pane operation did not apply."), text: z.string().describe("The explanation for the answer.") }).meta({ id: "PaneAnswerOutput", description: "An answer explaining why a pane operation did not apply." });
export const KEYS_OUTPUT = z.strictObject({ target: z.string().describe("The pane handle receiving the keys."), keys: z.array(z.string()).describe("The keys sent."), sent: z.literal(true).describe("Whether the keys were sent.") }).meta({ id: "KeysOutput", description: "The keys sent to a pane." });
export const PEEK_OUTPUT = z.strictObject({ target: z.string().describe("The requested agent target."), host: z.string().nullable().describe("The host the screen came from, or null for this host."), pane: z.string().describe("The pane handle read."), screen: z.string().describe("The screen contents."), lines: z.number().describe("The number of screen lines requested.") }).meta({ id: "PeekOutput", description: "A snapshot of an agent's pane." });
export const TAB_LIST_OUTPUT = z.array(BACKEND_GROUP).meta({ id: "TabListOutput", description: "The tabs of the caller's plexer." });
export const TAB_NEW_OUTPUT = z.strictObject({ group: BACKEND_GROUP.describe("The new tab."), rootHandle: z.string().describe("The root pane handle of the new tab.") }).meta({ id: "TabNewOutput", description: "The created tab and its root pane." });
export const TAB_RENAME_OUTPUT = z.strictObject({ tab: z.string().describe("The tab identifier."), label: z.string().describe("The new tab label."), renamed: z.literal(true).describe("Whether the tab was renamed.") }).meta({ id: "TabRenameOutput", description: "The renamed tab." });
export const TAB_CLOSE_OUTPUT = z.strictObject({ tab: z.string().describe("The tab identifier."), closed: z.literal(true).describe("Whether the tab was closed.") }).meta({ id: "TabCloseOutput", description: "The closed tab." });
export const TAB_FOCUS_OUTPUT = z.strictObject({ tab: z.string().describe("The tab identifier."), focused: z.literal(true).describe("Whether the tab was focused.") }).meta({ id: "TabFocusOutput", description: "The focused tab." });
export const FOCUS_OUTPUT = z.strictObject({ target: z.string().describe("The pane handle focused."), focused: z.literal(true).describe("Whether the pane was focused.") }).meta({ id: "FocusOutput", description: "The focused pane." });
export const ZOOM_OUTPUT = z.strictObject({ target: z.string().describe("The pane handle changed."), mode: ZOOM_MODE.describe("The zoom mode applied."), zoomed: z.literal(true).describe("Whether the zoom mode was applied.") }).meta({ id: "ZoomOutput", description: "The zoom mode applied to a pane." });
export const MOVE_OUTPUT = z.strictObject({ target: z.string().describe("The pane handle moved."), moved: z.literal(true).describe("Whether the pane was moved."), newTab: z.boolean().describe("Whether the pane was moved to a new tab."), tab: z.string().nullable().describe("The destination tab, or null when none."), }).meta({ id: "MoveOutput", description: "The result of moving a pane." });

export const QUEUE_REAP_OUTPUT = z.strictObject({ id: z.string().describe("The id of the reaped task."), state: z.literal("reaped").describe("The task state after reaping.") }).meta({ id: "QueueReapOutput", description: "The task removed from the queue." });
export const QUEUE_LOAD_OUTPUT = z.array(TASK_REC).meta({ id: "QueueLoadOutput", description: "The tasks loaded into the queue." });
export const QUEUE_LIST_OUTPUT = z.array(TASK_REC).meta({ id: "QueueListOutput", description: "The queued tasks." });
export const QUEUE_HISTORY_OUTPUT = z.array(TASK_REC).meta({ id: "QueueHistoryOutput", description: "The queued task history." });

export const SPACE_LIST_ROW = z.strictObject({ id: z.string().describe("The space id."), name: z.string().describe("The space name."), home: z.boolean().describe("Whether a plexer home exists for the space.") }).meta({ id: "SpaceListRow", description: "A space as the list command presents it." });
export const SPACE_LIST_OUTPUT = z.strictObject({ spaces: z.array(SPACE_LIST_ROW).describe("The spaces and whether each has a home.") }).meta({ id: "SpaceListOutput", description: "The spaces visible to the caller." });
export const SPACE_CREATE_OUTPUT = z.strictObject({ space: SPACE_ROW.describe("The created space."), home: SPACE_HOME_CREATE.describe("What happened to the space home.") }).meta({ id: "SpaceCreateOutput", description: "The created space and the result for its plexer home." });
export const SPACE_RENAME_OUTPUT = z.strictObject({ space: SPACE_ROW.describe("The renamed space."), renamed: z.literal(true).describe("Whether the space was renamed."), home: SPACE_HOME_RENAME.describe("What happened to the space home.") }).meta({ id: "SpaceRenameOutput", description: "The renamed space and the result for its plexer home." });
export const SPACE_DELETE_OUTPUT = z.strictObject({ space: SPACE_ROW.describe("The deleted space."), deleted: z.literal(true).describe("Whether the space was deleted."), home: SPACE_HOME_DELETE.describe("What happened to the space home.") }).meta({ id: "SpaceDeleteOutput", description: "The deleted space and the result for its plexer home." });
export const SPACE_FOCUS_OUTPUT = z.strictObject({ space: SPACE_ROW.describe("The focused space."), focused: z.literal(true).describe("Whether the space was focused.") }).meta({ id: "SpaceFocusOutput", description: "The focused space." });

export const HOST_LIST_OUTPUT = z.array(HOST_LINK_VIEW).meta({ id: "HostListOutput", description: "The linked hosts and their link status." });

export type SpawnOutput = z.infer<typeof SPAWN_OUTPUT>;
export type PaneListOutput = z.infer<typeof PANE_LIST_OUTPUT>;
export type PaneAnswerOutput = z.infer<typeof PANE_ANSWER_OUTPUT>;
export type KeysOutput = z.infer<typeof KEYS_OUTPUT>;
export type PeekOutput = z.infer<typeof PEEK_OUTPUT>;
export type TabListOutput = z.infer<typeof TAB_LIST_OUTPUT>;
export type TabNewOutput = z.infer<typeof TAB_NEW_OUTPUT>;
export type TabRenameOutput = z.infer<typeof TAB_RENAME_OUTPUT>;
export type TabCloseOutput = z.infer<typeof TAB_CLOSE_OUTPUT>;
export type TabFocusOutput = z.infer<typeof TAB_FOCUS_OUTPUT>;
export type FocusOutput = z.infer<typeof FOCUS_OUTPUT>;
export type ZoomOutput = z.infer<typeof ZOOM_OUTPUT>;
export type MoveOutput = z.infer<typeof MOVE_OUTPUT>;
export type QueueReapOutput = z.infer<typeof QUEUE_REAP_OUTPUT>;
export type QueueLoadOutput = z.infer<typeof QUEUE_LOAD_OUTPUT>;
export type QueueListOutput = z.infer<typeof QUEUE_LIST_OUTPUT>;
export type QueueHistoryOutput = z.infer<typeof QUEUE_HISTORY_OUTPUT>;
export type HostListOutput = z.infer<typeof HOST_LIST_OUTPUT>;
export type SpaceListOutput = z.infer<typeof SPACE_LIST_OUTPUT>;
export type SpaceCreateOutput = z.infer<typeof SPACE_CREATE_OUTPUT>;
export type SpaceRenameOutput = z.infer<typeof SPACE_RENAME_OUTPUT>;
export type SpaceDeleteOutput = z.infer<typeof SPACE_DELETE_OUTPUT>;
export type SpaceFocusOutput = z.infer<typeof SPACE_FOCUS_OUTPUT>;

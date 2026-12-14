import { z } from "zod";
import { CHROME_STATE } from "../enums.ts";
import { FLEET_CAPACITY, FLEET_NAMES, STATUS_ROW } from "../shapes/fleet.ts";

const CLOSE_OUTCOME = z.strictObject({
  target: z.string().describe("The target agent key."),
  handle: z.string().nullable().describe("The target's environment handle, or null when no pane interval is open."),
  outcome: z.enum(["done", "error"]).describe("Whether closing the target succeeded."),
  error: z.string().nullable().describe("The close error, or null when closing succeeded."),
}).meta({ id: "CloseOutcome", description: "The outcome of closing one target." });

const RESET_RESULT = z.strictObject({
  target: z.string().describe("The target's environment handle."),
  cleared: z.literal(true).describe("Whether the session was cleared."),
  ready: z.literal(true).describe("Whether the agent is ready."),
}).meta({ id: "ResetResult", description: "The result of clearing one agent session." });


export const ABORT_OUTPUT = z.strictObject({ target: z.string().describe("The target agent key."), aborted: z.literal(true).describe("Whether the turn was aborted.") }).meta({ id: "AbortOutput", description: "The result of aborting an agent turn." });
export const CLOSE_OUTPUT = z.strictObject({
  closed: z.array(z.string()).describe("The agent keys successfully closed."),
  results: z.array(CLOSE_OUTCOME).describe("The outcome for each requested target."),
  requested: z.number().describe("The number of requested targets."),
  ok: z.number().describe("The number of targets successfully closed."),
  stream: z.boolean().describe("Whether the command ended orch streams."),
}).meta({ id: "CloseOutput", description: "The results of closing targets and any requested streams." });
export const RESET_OUTPUT = RESET_RESULT.or(z.array(RESET_RESULT)).meta({ id: "ResetOutput", description: "The result of resetting one or more agent sessions." });
export const RENAME_OUTPUT = z.strictObject({
  target: z.string().describe("The target's environment handle."),
  key: z.string().describe("The target agent key."),
  name: z.string().describe("The assigned name."),
  paneLabel: z.boolean().describe("Whether the pane label was changed instead of the agent name."),
  renamed: z.literal(true).describe("Whether the rename completed."),
  chrome: CHROME_STATE.describe("What happened to the pane border."),
  chromeError: z.string().nullable().describe("The pane border error, or null when there was none."),
}).meta({ id: "RenameOutput", description: "The result of renaming an agent or pane label." });
export const STATUS_CAPACITY_OUTPUT = z.strictObject({
  capacity: FLEET_CAPACITY.describe("The fleet capacity."),
  memory: z.strictObject({ availableMb: z.number().describe("Available memory in megabytes."), floorMb: z.number().describe("The configured minimum free memory in megabytes.") }).meta({ id: "StatusMemory", description: "Memory available to the fleet and its configured floor." }).describe("Memory capacity details."),
}).meta({ id: "StatusCapacityOutput", description: "The fleet capacity and memory status." });
export const STATUS_OUTPUT = z.strictObject({
  names: FLEET_NAMES,
  rows: z.array(STATUS_ROW.partial().meta({ id: "StatusOutputRow", description: "A visible status row with only the selected columns." })).describe("The visible status rows."),
}).meta({ id: "StatusOutput", description: "The selected status rows and their displayed columns." });

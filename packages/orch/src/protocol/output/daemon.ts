import { z } from "zod";
import { RPC_RESULTS } from "../methods.ts";
import { CALLER } from "../shapes/caller.ts";
import { RUN_RECORD } from "../shapes/fleet.ts";
import { positiveInt } from "../shapes/text.ts";

export const WHOAMI_OUTPUT = z.strictObject({
  caller: CALLER.describe("What this calling process says about itself."),
  self: RPC_RESULTS.self.describe("What orchd resolved this caller to."),
}).meta({ id: "WhoamiOutput", description: "The caller's credential and the identity orchd resolved for it." });

export const RUNS_OUTPUT = z.array(RUN_RECORD).meta({ id: "RunsOutput", description: "The dispatch runs returned by orch runs." });

export const DAEMON_START_OUTPUT = z.strictObject({
  running: z.literal(true).describe("Whether the daemon is running."),
  pid: positiveInt.describe("The daemon process identifier."),
  started: z.boolean().describe("Whether this command started the daemon."),
}).meta({ id: "DaemonStartOutput", description: "Whether orchd is running and whether this command started it." });

export const DAEMON_STOP_OUTPUT = z.strictObject({
  running: z.literal(false).describe("Whether the daemon is running."),
  stopped: z.boolean().describe("Whether this command stopped the daemon."),
  pid: positiveInt.optional().describe("The process identifier of the daemon that was stopped."),
  held: z.number().int().nonnegative().nullable().optional().describe("How many held agents ended when the daemon stopped, or null when unknown."),
}).meta({ id: "DaemonStopOutput", description: "Whether orchd was running and whether this command stopped it." });

export const DAEMON_DOWN_OUTPUT = z.strictObject({
  running: z.literal(false).describe("Whether the daemon is running."),
  reason: z.string().describe("Why orchd did not answer."),
}).meta({ id: "DaemonDownOutput", description: "The reason orchd did not answer a status request." });

export const DAEMON_RELOAD_OUTPUT = z.strictObject({
  reloaded: z.literal(true).describe("Whether orchd was reloaded."),
  pid: positiveInt.describe("The process identifier of the reloaded daemon."),
  codeHash: z.string().describe("The hash of the code running in the reloaded daemon."),
  held: z.number().int().nonnegative().describe("How many agents were held by the daemon before it reloaded."),
}).meta({ id: "DaemonReloadOutput", description: "The reloaded daemon and the number of held agents it ended." });

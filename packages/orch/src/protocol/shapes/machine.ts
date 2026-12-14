import { CHECK_STATUS, DELIVERY_ACK } from "../enums.ts";
import { namedId } from "./text.ts";
import { z } from "zod";

export const OK = z.strictObject({ ok: z.literal(true).describe("Always true: the call did what it was asked.") }).meta({ id: "Ok", description: "A bare success reply." });

export const ACCEPTED = z.strictObject({
  accepted: z.literal(true).describe("Always true: the daemon accepted the write."),
  id: z.string().describe("The id the daemon gave the accepted write."),
  ack: DELIVERY_ACK,
}).meta({ id: "Accepted", description: "A write the daemon accepted, with its id and how it will be delivered." });

/** Shared here, not in methods.ts: the peer-drive result in shapes/pane.ts builds on it, and
 *  methods.ts imports pane.ts, so defining it there would be a load cycle. */
export const MESSAGE_SENT = ACCEPTED.extend({
  answered: z.boolean().describe("Whether the message answered the question the target was asking."),
}).meta({ id: "MessageSent", description: "A message the daemon accepted, and whether it answered the question its target was asking." });

export const SUBSYSTEM = z.enum(["running", "stopped"]).meta({ id: "Subsystem", description: "Whether a background subsystem of the daemon is running or stopped." });

export const CHECK_FINDING = z.strictObject({
  id: z.string().describe("The stable id of the check, such as malformed-presence."),
  label: z.string().describe("The human-readable name of the check."),
  status: CHECK_STATUS,
  detail: z.string().describe("What the check found, in one line or more."),
  fix: z.strictObject({
    description: z.string().describe("What the fix does, in words a human can read."),
    destructive: z.boolean().optional().describe("Whether the fix deletes data, so a caller asks first."),
  }).meta({ id: "CheckFix", description: "The fix a check offers, described and never carried." }).optional().describe("The fix the check offers, when it has one. orchd applies it only when asked."),
  backends: z.array(z.strictObject({
    id: z.string().describe("The id of the backend this report describes."),
    detected: z.boolean().optional().describe("Whether the backend is available on this host."),
    enabled: z.boolean().optional().describe("Whether the human enabled this backend in settings."),
    active: z.boolean().optional().describe("Whether this is the backend orch is using now."),
    insideSession: z.boolean().describe("Whether the calling process runs inside this backend's session."),
    roles: z.array(z.string()).readonly().describe("The roles this backend fills, such as placement or agentInput."),
    space: z.string().nullable().describe("The backend's grouping for the calling process, or null when it has none."),
  }).meta({ id: "CheckBackend", description: "What a check found about one backend on this host." })).optional().describe("The backends the check looked at, one report each."),
  ignoredRecords: z.array(z.strictObject({
    path: z.string().describe("The path of the malformed record."),
    reason: z.string().describe("Why the record was ignored."),
  }).meta({ id: "IgnoredRecord", description: "A malformed record a check skipped, and why." })).optional().describe("Malformed records the check found and skipped, each with its path and reason."),
}).meta({ id: "CheckFinding", description: "A check result as orchd reports it over the socket: the fix is described, never carried. orchd applies it when asked." });
export type CheckFinding = z.infer<typeof CHECK_FINDING>;

export const NOTIFIER_CHOICE = z.strictObject({
  id: z.string().describe("The id of the notifier."),
  label: z.string().describe("The name shown to the human when choosing a notifier."),
  available: z.boolean().describe("Whether this host can use the notifier now."),
  remediation: z.string().describe("What the human does to make the notifier available, when it is not."),
  requiredFields: z.array(z.strictObject({
    name: z.string().describe("The config key the notifier reads."),
    label: z.string().describe("The prompt shown to the human for this value."),
    description: z.string().optional().describe("Extra text explaining this value."),
    secret: z.boolean().optional().describe("Whether setup and doctor redact this value."),
  }).meta({ id: "NotifierField", description: "One configuration value a notifier needs from the human." })).readonly().describe("The configuration values the notifier needs from the human."),
}).meta({ id: "NotifierChoice", description: "A notifier orch can be set up with, and whether this host can use it now." });
export type NotifierChoice = z.infer<typeof NOTIFIER_CHOICE>;

export const PEER_ORCH = z.strictObject({
  ...namedId("The id of the other orch.", "The name of the other orch."),
  label: z.string().nullable().describe("The label the human gave the other orch, or null when it has none."),
  harness: z.string().describe("The harness the other orch runs under."),
  space: z.string().nullable().describe("The space the other orch sits in, or null when it has none."),
  host: z.string().describe("The host the other orch runs on."),
  cwd: z.string().describe("The working directory the other orch was started in."),
  project: z.string().describe("The repository the other orch's cwd sits in, else the cwd."),
}).meta({ id: "PeerOrch", description: "One other leading orch the caller may talk to. `project` is the repository its cwd sits in, else the cwd." });

export type PeerOrch = z.infer<typeof PEER_ORCH>;

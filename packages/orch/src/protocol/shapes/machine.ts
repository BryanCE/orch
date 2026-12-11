import { CHECK_STATUS, DELIVERY_ACK } from "../enums.ts";
import { z } from "zod";

export const OK = z.object({ ok: z.literal(true) }).meta({ id: "Ok" });

export const ACCEPTED = z.object({
  accepted: z.literal(true),
  id: z.string(),
  ack: DELIVERY_ACK,
}).meta({ id: "Accepted" });

export const SUBSYSTEM = z.enum(["running", "stopped"]).meta({ id: "Subsystem" });

export const CHECK_FINDING = z.object({
  id: z.string(),
  label: z.string(),
  status: CHECK_STATUS,
  detail: z.string(),
  fix: z.object({ description: z.string(), destructive: z.boolean().optional() }).optional(),
  backends: z.array(z.object({
    id: z.string(),
    detected: z.boolean().optional(),
    enabled: z.boolean().optional(),
    active: z.boolean().optional(),
    insideSession: z.boolean(),
    roles: z.array(z.string()).readonly(),
    space: z.string().nullable(),
  })).optional(),
  ignoredRecords: z.array(z.object({ path: z.string(), reason: z.string() })).optional(),
}).meta({ id: "CheckFinding" });
/** A check result as orchd reports it over the socket: the fix is described, never carried.
 *  orchd applies it when asked. */
export type CheckFinding = z.infer<typeof CHECK_FINDING>;

export const NOTIFIER_CHOICE = z.object({
  id: z.string(),
  label: z.string(),
  available: z.boolean(),
  remediation: z.string(),
  requiredFields: z.array(z.object({ name: z.string(), label: z.string(), description: z.string().optional(), secret: z.boolean().optional() })).readonly(),
}).meta({ id: "NotifierChoice" });
export type NotifierChoice = z.infer<typeof NOTIFIER_CHOICE>;

/** One other leading orch the caller may talk to. `project` is the repository its cwd sits in, else the cwd. */
export const PEER_ORCH = z.object({ id: z.string(), name: z.string(), label: z.string().nullable(), harness: z.string(), space: z.string().nullable(), host: z.string(), cwd: z.string(), project: z.string() }).meta({ id: "PeerOrch" });

export type PeerOrch = z.infer<typeof PEER_ORCH>;

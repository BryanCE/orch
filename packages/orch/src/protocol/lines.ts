import { z } from "zod";
import { BRIDGE_DELIVERY } from "./bridge.ts";
import { NOTIFY_EVENT } from "./notify.ts";
import { SCREEN_CHUNK_KEYED } from "./screen.ts";

export const RPC_ERROR_CODES = [
  "INVALID_REQUEST", "INVALID_PARAMS", "METHOD_NOT_FOUND", "HANDLER_ERROR",
  "UNKNOWN_AGENT", "IDENTITY_REQUIRED", "IDENTITY_UNAVAILABLE", "RPC_ERROR", "MONITOR_ARMED",
] as const;
export const RPC_ERROR_CODE = z.enum(RPC_ERROR_CODES);
export type RpcErrorCode = z.infer<typeof RPC_ERROR_CODE>;

export const REQUEST_ID = z.number().int().nullable();
export const REPLY_LINE = z.object({ id: REQUEST_ID, result: z.unknown() }).strict();
export const ERROR_LINE = z.object({
  id: REQUEST_ID,
  error: z.object({
    code: RPC_ERROR_CODE,
    message: z.string(),
    data: z.unknown().optional(),
  }).strict(),
}).strict();
export const EVENT_LINE = z.object({ event: NOTIFY_EVENT, seq: z.number().int().optional() }).strict();
export const DELIVERY_LINE = z.object({ delivery: BRIDGE_DELIVERY }).strict();
export const MONITOR_LINE = z.object({ monitor: z.object({ seq: z.number().int(), line: z.string() }).strict() }).strict();
export const GAP_LINE = z.object({ gap: z.literal(true), oldestSeq: z.number().int() }).strict();
export const SNAPSHOT_REQUIRED_LINE = z.object({ snapshotRequired: z.literal(true) }).strict();
export const SCREEN_LINE = z.object({ screen: SCREEN_CHUNK_KEYED }).strict();

export const SERVER_LINE = z.union([
  REPLY_LINE,
  ERROR_LINE,
  EVENT_LINE,
  DELIVERY_LINE,
  MONITOR_LINE,
  GAP_LINE,
  SNAPSHOT_REQUIRED_LINE,
  SCREEN_LINE,
]);

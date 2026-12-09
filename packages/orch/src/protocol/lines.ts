import { z } from "zod";
import { BRIDGE_DELIVERY } from "./bridge.ts";
import { NOTIFY_EVENT } from "./notify.ts";
import { SCREEN_CHUNK } from "./screen.ts";

export const RPC_ERROR_CODES = [
  "INVALID_REQUEST", "INVALID_PARAMS", "METHOD_NOT_FOUND", "HANDLER_ERROR",
  "UNKNOWN_AGENT", "IDENTITY_REQUIRED", "IDENTITY_UNAVAILABLE", "RPC_ERROR", "MONITOR_ARMED",
] as const;
export const RPC_ERROR_CODE = z.enum(RPC_ERROR_CODES);
export type RpcErrorCode = z.infer<typeof RPC_ERROR_CODE>;
export const RPC_ERROR = z.object({
  code: RPC_ERROR_CODE,
  message: z.string(),
  data: z.unknown().optional(),
}).strict().meta({ id: "RPCError" });

export const REQUEST_ID = z.number().int().nullable();
export const REPLY_LINE = z.object({ kind: z.literal("reply"), id: REQUEST_ID, result: z.unknown() }).strict();
export const ERROR_LINE = z.object({
  kind: z.literal("error"),
  id: REQUEST_ID,
  error: RPC_ERROR,
}).strict();
export const EVENT_LINE = z.object({ kind: z.literal("event"), event: NOTIFY_EVENT, seq: z.number().int().optional() }).strict();
export const DELIVERY_LINE = z.object({ kind: z.literal("delivery"), delivery: BRIDGE_DELIVERY }).strict();
export const MONITOR_LINE = z.object({ kind: z.literal("monitor"), seq: z.number().int(), line: z.string() }).strict();
export const SNAPSHOT_REQUIRED_LINE = z.object({ kind: z.literal("snapshot-required") }).strict();
export const SCREEN_LINE = z.object({ kind: z.literal("screen"), key: z.string(), chunk: SCREEN_CHUNK }).strict();

export const SERVER_LINE = z.discriminatedUnion("kind", [
  REPLY_LINE,
  ERROR_LINE,
  EVENT_LINE,
  DELIVERY_LINE,
  MONITOR_LINE,
  SNAPSHOT_REQUIRED_LINE,
  SCREEN_LINE,
]);

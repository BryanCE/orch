import { z } from "zod";
import { RPC_ERROR_CODE } from "./enums.ts";
import { BRIDGE_DELIVERY } from "./bridge.ts";
import { NOTIFY_EVENT } from "./notify.ts";
import { SCREEN_CHUNK } from "./screen.ts";

export const RPC_ERROR = z.object({
  code: RPC_ERROR_CODE,
  message: z.string(),
  data: z.unknown().optional(),
}).strict().meta({ id: "RPCError" });

export const REQUEST_ID = z.number().int().nullable();
export const REQUEST_LINE = z.object({ id: REQUEST_ID.optional(), method: z.string().min(1), params: z.unknown().optional(), once: z.string().optional() }).meta({ id: "RequestLine" });
export const REPLY_LINE = z.object({ kind: z.literal("reply"), id: REQUEST_ID, result: z.unknown() }).strict().meta({ id: "ReplyLine" });
export const ERROR_LINE = z.object({
  kind: z.literal("error"),
  id: REQUEST_ID,
  error: RPC_ERROR,
}).strict().meta({ id: "ErrorLine" });
const EVENT_LINE = z.object({ kind: z.literal("event"), event: NOTIFY_EVENT, seq: z.number().int().optional() }).strict().meta({ id: "EventLine" });
const DELIVERY_LINE = z.object({ kind: z.literal("delivery"), delivery: BRIDGE_DELIVERY }).strict().meta({ id: "DeliveryLine" });
const MONITOR_LINE = z.object({ kind: z.literal("monitor"), seq: z.number().int(), line: z.string() }).strict().meta({ id: "MonitorLine" });
const SNAPSHOT_REQUIRED_LINE = z.object({ kind: z.literal("snapshot-required") }).strict().meta({ id: "SnapshotRequiredLine" });
const SCREEN_LINE = z.object({ kind: z.literal("screen"), key: z.string(), chunk: SCREEN_CHUNK }).strict().meta({ id: "ScreenLine" });

export const SERVER_LINE = z.discriminatedUnion("kind", [
  REPLY_LINE,
  ERROR_LINE,
  EVENT_LINE,
  DELIVERY_LINE,
  MONITOR_LINE,
  SNAPSHOT_REQUIRED_LINE,
  SCREEN_LINE,
]).meta({ id: "ServerLine" });
export type RpcLine = z.infer<typeof SERVER_LINE>;

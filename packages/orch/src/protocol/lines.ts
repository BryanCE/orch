import { z } from "zod";
import type { RpcMethod } from "./methods.ts";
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
/** One monitor line rendered for a watcher, and the event seq it came from. */
export const MONITOR_ENTRY = z.object({ seq: z.number().int(), line: z.string() }).strict().meta({ id: "MonitorEntry" });
export type MonitorEntry = z.infer<typeof MONITOR_ENTRY>;
const MONITOR_LINE = MONITOR_ENTRY.extend({ kind: z.literal("monitor") }).strict().meta({ id: "MonitorLine" });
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

/** What each stream method pushes after its reply, until the stream ends. A method not named here
 *  answers with its one reply or error line. The envelope keeps a stream method's response open,
 *  and the OpenAPI export names these lines as its response items. */
export const RPC_STREAMS = {
  "subscribe-events": z.discriminatedUnion("kind", [EVENT_LINE, SNAPSHOT_REQUIRED_LINE]).meta({ id: "SubscribeEventsLine" }),
  watch: z.discriminatedUnion("kind", [MONITOR_LINE, SNAPSHOT_REQUIRED_LINE]).meta({ id: "WatchLine" }),
  attach: DELIVERY_LINE,
  "attach-screen": SCREEN_LINE,
  "host-authorize": SCREEN_LINE,
  "peer-attach-screen": SCREEN_LINE,
} as const satisfies Partial<Record<RpcMethod, z.ZodType>>;
export type StreamMethod = keyof typeof RPC_STREAMS;

export function isStreamMethod(method: string): method is StreamMethod {
  return Object.hasOwn(RPC_STREAMS, method);
}

import { z } from "zod";
import type { RpcMethod } from "./methods.ts";
import { RPC_ERROR_CODE } from "./enums.ts";
import { BRIDGE_DELIVERY } from "./bridge.ts";
import { NOTIFY_EVENT } from "./notify.ts";
import { SCREEN_CHUNK } from "./screen.ts";

/** The byte framing shared by every socket line. */
export const SOCKET_FRAMING = { encoding: "utf-8", delimiter: "\n", unit: "one JSON value per line" } as const;

export const RPC_ERROR = z.strictObject({
  code: RPC_ERROR_CODE,
  message: z.string().describe("The human-readable message that says what went wrong."),
}).strict().meta({ id: "RPCError", description: "The error a failed RPC call returns." });

export const REQUEST_ID = z.number().int().safe().nullable();
export const REQUEST_LINE = z.strictObject({
  id: REQUEST_ID.optional().describe("The request id the reply carries back, absent when the request has none."),
  method: z.string().min(1).describe("The RPC method the request calls."),
  params: z.unknown().optional().describe("The arguments of the method, checked against that method's schema."),
  once: z.string().optional().describe("An id a linked host sends so the daemon does the request once, even when it is sent again."),
}).meta({ id: "RequestLine", description: "One request line a client sends to the daemon." });
export const REPLY_LINE = z.strictObject({
  kind: z.literal("reply").describe("Discriminator: a reply to a request."),
  id: REQUEST_ID.describe("The id of the request this reply answers."),
  result: z.unknown().describe("The result the method returned."),
}).strict().meta({ id: "ReplyLine", description: "A line the daemon sends back with the result of a request." });
export const ERROR_LINE = z.strictObject({
  kind: z.literal("error").describe("Discriminator: an error answering a request."),
  id: REQUEST_ID.describe("The id of the request this error answers, or null when the request id could not be read."),
  error: RPC_ERROR,
}).strict().meta({ id: "ErrorLine", description: "A line the daemon sends back when a request fails." });
const EVENT_LINE = z.strictObject({
  kind: z.literal("event").describe("Discriminator: an event from the daemon's stream."),
  event: NOTIFY_EVENT.describe("The event the line carries."),
  seq: z.number().int().optional().describe("The sequence number of the event, when the line has one."),
}).strict().meta({ id: "EventLine", description: "A line carrying one event from the daemon's stream." });
const DELIVERY_LINE = z.strictObject({
  kind: z.literal("delivery").describe("Discriminator: a bridge delivery."),
  delivery: BRIDGE_DELIVERY,
}).strict().meta({ id: "DeliveryLine", description: "A line carrying one bridge delivery down a link." });
export const MONITOR_ENTRY = z.strictObject({
  seq: z.number().int().describe("The sequence number of the event the line came from."),
  line: z.string().describe("The monitor line, rendered by the grammar in docs/monitor-lines.md."),
}).strict().meta({ id: "MonitorEntry", description: "One monitor line rendered for a watcher, and the event seq it came from." });
export type MonitorEntry = z.infer<typeof MONITOR_ENTRY>;
const MONITOR_LINE = MONITOR_ENTRY.extend({ kind: z.literal("monitor").describe("Discriminator: a monitor line.") }).strict().meta({ id: "MonitorLine", description: "A monitor line pushed to a watcher." });
const SNAPSHOT_REQUIRED_LINE = z.strictObject({
  kind: z.literal("snapshot-required").describe("Discriminator: the events the client asked for are no longer kept, so it must take a snapshot."),
}).strict().meta({ id: "SnapshotRequiredLine", description: "A line telling the client to take a snapshot before the stream continues." });
const SCREEN_LINE = z.strictObject({
  kind: z.literal("screen").describe("Discriminator: a piece of an agent's screen."),
  key: z.string().describe("The key of the agent whose screen the piece is from."),
  chunk: SCREEN_CHUNK,
}).strict().meta({ id: "ScreenLine", description: "A line carrying one piece of an agent's screen." });

export const SERVER_LINE = z.discriminatedUnion("kind", [
  REPLY_LINE,
  ERROR_LINE,
  EVENT_LINE,
  DELIVERY_LINE,
  MONITOR_LINE,
  SNAPSHOT_REQUIRED_LINE,
  SCREEN_LINE,
]).meta({ id: "ServerLine", description: "Any line the daemon sends a client: a reply, an error, or a stream line." });
export type RpcLine = z.infer<typeof SERVER_LINE>;

/** What each stream method pushes after its reply, until the stream ends. A method not named here
 *  answers with its one reply or error line. The envelope keeps a stream method's response open,
 *  and the OpenAPI export names these lines as its response items. */
export const RPC_STREAMS = {
  "subscribe-events": z.discriminatedUnion("kind", [EVENT_LINE, SNAPSHOT_REQUIRED_LINE]).meta({ id: "SubscribeEventsLine", description: "A line the subscribe-events stream pushes: an event, or a request to take a snapshot." }),
  watch: z.discriminatedUnion("kind", [MONITOR_LINE, SNAPSHOT_REQUIRED_LINE]).meta({ id: "WatchLine", description: "A line the watch stream pushes: a monitor line, or a request to take a snapshot." }),
  attach: DELIVERY_LINE,
  "attach-screen": SCREEN_LINE,
  "host-authorize": SCREEN_LINE,
  "peer-attach-screen": SCREEN_LINE,
} as const satisfies Partial<Record<RpcMethod, z.ZodType>>;
export type StreamMethod = keyof typeof RPC_STREAMS;

export function isStreamMethod(method: string): method is StreamMethod {
  return Object.hasOwn(RPC_STREAMS, method);
}

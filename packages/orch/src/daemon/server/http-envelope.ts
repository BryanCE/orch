// The HTTP envelope of the daemon protocol: HTTP start lines are REST calls routed by ROUTES;
// connections without a start line carry bare JSON request lines.
import { Buffer } from "node:buffer";
import { STATUS_CODES } from "node:http";
import { z } from "zod";
import { CALLER_HEADER, CONTENT_TYPES, STATUS_BY_CODE } from "../../protocol/http.ts";
import { RPC_PARAMS } from "../../protocol/methods.ts";
import { BODYLESS_VERBS, HTTP_VERBS, queryParams, routeMatcher, type HttpVerb, type RouteMatch } from "../../protocol/routes.ts";
import { ROUTES } from "../../protocol/route-table.ts";
import { isStreamMethod, type RpcLine } from "../../protocol/lines.ts";
import { isRecord } from "../../json.ts";

/** Byte value of a line-feed character. */
const LINE_FEED_BYTE = 10;

export interface ExchangeSocket {
  write(text: string): unknown;
  end(): unknown;
}

/** One REST call: its params from the path, the query and the JSON body in, its answer out. */
interface RestCall {
  readonly match: RouteMatch;
  readonly verb: HttpVerb;
  readonly query: URLSearchParams;
  readonly caller: string | undefined;
}

export interface CallExchange {
  /** Body bytes not yet read. */
  unread: number;
  readonly call: RestCall;
}

export type HttpExchange = CallExchange;

export interface EnvelopeOptions {
  /** The bearer token an exchange must carry, or null where the transport itself is private. */
  readonly token: string | null;
  readonly onExchange: (exchange: HttpExchange) => void;
  readonly onLine: (line: string) => void;
}

interface Head {
  readonly call: RestCall;
  readonly length: number | undefined;
  readonly bearer: string | undefined;
  readonly caller: string | undefined;
}

type Phase =
  | { readonly at: "start" | "lines" | "closed" }
  | { readonly at: "head"; readonly head: Head }
  | { readonly at: "body"; readonly exchange: HttpExchange };

const START_LINE = /^([A-Z]+) (\S+) HTTP\/1\.[01]$/;
const ACCEPTED = `HTTP/1.1 200 OK\r\nContent-Type: ${CONTENT_TYPES.lines}\r\nConnection: close\r\n\r\n`;
/** The request id a REST call carries: one call, one id. */
const CALL_ID = 1;
const CLOSED: Phase = { at: "closed" };

/** The whole HTTP response to a one-reply call: its result as JSON, or its error with that error's status. */
export function callAnswer(response: Extract<RpcLine, { kind: "reply" | "error" }>): string {
  const status = response.kind === "reply" ? 200 : STATUS_BY_CODE[response.error.code];
  const body = JSON.stringify(response.kind === "reply" ? response.result : response.error) ?? "null";
  return `HTTP/1.1 ${status} ${STATUS_CODES[status]}\r\nContent-Type: ${CONTENT_TYPES.json}\r\nContent-Length: ${Buffer.byteLength(body)}\r\nConnection: close\r\n\r\n${body}`;
}

function refuse(socket: ExchangeSocket, status: string): Phase {
  socket.write(`HTTP/1.1 ${status}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n`);
  socket.end();
  return CLOSED;
}

const MATCH_ROUTE = routeMatcher(ROUTES);

function isHttpVerb(value: string): value is HttpVerb {
  return HTTP_VERBS.some((verb) => verb === value);
}

function readStartLine(socket: ExchangeSocket, line: string): Phase {
  const start = START_LINE.exec(line);
  if (start === null) return { at: "lines" };
  const target = start[2] ?? "";
  const queryIndex = target.indexOf("?");
  const path = queryIndex < 0 ? target : target.slice(0, queryIndex);
  const search = queryIndex < 0 ? "" : target.slice(queryIndex + 1);
  const rawVerb = (start[1] ?? "").toLowerCase();
  if (!isHttpVerb(rawVerb)) return refuse(socket, "405 Method Not Allowed");
  const match = MATCH_ROUTE(rawVerb, path);
  if (match === "no-path") return refuse(socket, "404 Not Found");
  if (match === "no-verb") return refuse(socket, "405 Method Not Allowed");
  return { at: "head", head: { call: { match, verb: rawVerb, query: new URLSearchParams(search), caller: undefined }, length: undefined, bearer: undefined, caller: undefined } };
}

function withHeader(head: Head, line: string): Head {
  const colon = line.indexOf(":");
  const name = line.slice(0, colon).trim().toLowerCase();
  const text = line.slice(colon + 1).trim();
  if (name === "content-length") return { ...head, length: /^\d+$/.test(text) && Number.isSafeInteger(Number(text)) ? Number(text) : undefined };
  if (name === "authorization") return { ...head, bearer: text.replace(/^Bearer +/i, "") };
  if (name === CALLER_HEADER) return { ...head, caller: text };
  return head;
}

function openExchange(socket: ExchangeSocket, head: Head, options: EnvelopeOptions): Phase {
  const length = head.length ?? (BODYLESS_VERBS.has(head.call.verb) ? 0 : undefined);
  if (length === undefined) return refuse(socket, "411 Length Required");
  if (options.token !== null && head.bearer !== options.token) return refuse(socket, "401 Unauthorized");
  const call: RestCall = { ...head.call, caller: head.caller };
  const exchange: HttpExchange = { unread: length, call };
  options.onExchange(exchange);
  return { at: "body", exchange };
}

/** Validate the complete body before sending a success header or dispatching a line. */
function readBody(socket: ExchangeSocket, exchange: HttpExchange, body: Buffer, options: EnvelopeOptions): Phase {
  const length = exchange.unread;
  const text = body.subarray(0, length).toString("utf8");
  const call = exchange.call;
  const schema = RPC_PARAMS[call.match.method];
  let bodyParams: Record<string, unknown> = {};
  if (!BODYLESS_VERBS.has(call.verb) && text.trim() !== "") {
    let parsed: unknown;
    try {
      parsed = JSON.parse(text);
    } catch {
      return refuse(socket, "400 Bad Request");
    }
    if (!isRecord(parsed)) return refuse(socket, "400 Bad Request");
    bodyParams = parsed;
  }
  let caller: unknown;
  if (call.caller !== undefined) {
    try {
      caller = JSON.parse(call.caller);
    } catch {
      return refuse(socket, "400 Bad Request");
    }
  }
  const params = { ...queryParams(schema, call.query), ...bodyParams, ...call.match.pathParams, ...(caller === undefined ? {} : { caller }) };
  exchange.unread = 0;
  if (isStreamMethod(call.match.method)) socket.write(ACCEPTED);
  options.onLine(JSON.stringify({ id: CALL_ID, method: call.match.method, ...(schema instanceof z.ZodUndefined && Object.keys(params).length === 0 ? {} : { params }) }));
  return CLOSED;
}

function readLine(socket: ExchangeSocket, phase: Phase, raw: string, options: EnvelopeOptions): Phase {
  const line = raw.replace(/\r$/, "");
  if (phase.at === "head") return line === "" ? openExchange(socket, phase.head, options) : { at: "head", head: withHeader(phase.head, line) };
  const next = phase.at === "start" ? readStartLine(socket, line) : phase;
  if (next.at === "lines") options.onLine(raw);
  return next;
}

/** Consume chunks, not lines: Content-Length also terminates a final line without a newline.
 * An incomplete body is retained without dispatch; EOF simply discards it with the connection. */
export function envelopeReader(socket: ExchangeSocket, options: EnvelopeOptions): (chunk: string | Uint8Array) => void {
  let phase: Phase = { at: "start" };
  let buffer = Buffer.alloc(0);
  return (chunk) => {
    if (phase.at === "closed") return;
    const bytes = typeof chunk === "string" ? Buffer.from(chunk, "utf8") : Buffer.from(chunk);
    buffer = Buffer.concat([buffer, bytes]);
    for (;;) {
      if (phase.at === "body") {
        if (buffer.length < phase.exchange.unread) return;
        phase = readBody(socket, phase.exchange, buffer, options);
      }
      if (phase.at === "closed") { buffer = Buffer.alloc(0); return; }
      const newline = buffer.indexOf(LINE_FEED_BYTE);
      if (newline < 0) return;
      const raw = buffer.subarray(0, newline).toString("utf8");
      buffer = buffer.subarray(newline + 1);
      phase = readLine(socket, phase, raw, options);
    }
  };
}

// The HTTP envelope of the daemon protocol: `/rpc` and `/next` carry request lines; `/rpc/<method>`
// carries one call. `/rpc` ends once every line is answered; `/next` ends at the first push.
import { Buffer } from "node:buffer";
import { CONTENT_TYPES, HTTP_PATHS } from "../../protocol/http.ts";
import { isRpcMethod, type RpcMethod } from "../../protocol/methods.ts";
import { isStreamMethod, type RpcLine } from "../../protocol/lines.ts";
import type { RpcErrorCode } from "../../protocol/enums.ts";

/** Byte value of a line-feed character. */
const LINE_FEED_BYTE = 10;

export interface ExchangeSocket {
  write(text: string): unknown;
  end(): unknown;
}

/** What ends a lines response: every line answered (`/rpc`), or the first delivery or monitor line pushed (`/next`). */
export type ExchangeEnd = "answered" | "delivered";

interface ExchangeCount {
  /** Body bytes not yet read. */
  unread: number;
  /** Request lines not yet answered. */
  owed: number;
}

/** An exchange of request lines on `/rpc` or `/next`. */
export interface LineExchange extends ExchangeCount {
  readonly ends: ExchangeEnd;
}

/** One call on `/rpc/<method>`: its params as JSON in, its answer out. */
export interface CallExchange extends ExchangeCount {
  readonly ends: "called";
  readonly method: RpcMethod;
}

export type HttpExchange = LineExchange | CallExchange;

export interface EnvelopeOptions {
  /** The bearer token an exchange must carry, or null where the transport itself is private. */
  readonly token: string | null;
  readonly onExchange: (exchange: HttpExchange) => void;
  readonly onLine: (line: string) => void;
}

interface Head {
  readonly ends: ExchangeEnd | "called";
  readonly method: RpcMethod | undefined;
  readonly length: number | undefined;
  readonly bearer: string | undefined;
}

type Phase =
  | { readonly at: "start" | "lines" | "closed" }
  | { readonly at: "head"; readonly head: Head }
  | { readonly at: "body"; readonly exchange: HttpExchange };

const START_LINE = /^([A-Z]+) (\S+) HTTP\/1\.[01]$/;
const END_BY_PATH: ReadonlyMap<string, ExchangeEnd> = new Map([[HTTP_PATHS.rpc, "answered"], [HTTP_PATHS.next, "delivered"]]);
const ACCEPTED = `HTTP/1.1 200 OK\r\nContent-Type: ${CONTENT_TYPES.lines}\r\nConnection: close\r\n\r\n`;
/** The request id a call on /rpc/<method> carries: one call, one id. */
const CALL_ID = 1;
const CLOSED: Phase = { at: "closed" };

export function exchangeAnswered(exchange: HttpExchange): boolean {
  return exchange.unread === 0 && exchange.owed === 0;
}

/** The HTTP status each error answers with on /rpc/<method>. */
const STATUS_BY_CODE: Record<RpcErrorCode, string> = {
  INVALID_REQUEST: "400 Bad Request",
  INVALID_PARAMS: "400 Bad Request",
  METHOD_NOT_FOUND: "404 Not Found",
  UNKNOWN_AGENT: "404 Not Found",
  IDENTITY_REQUIRED: "403 Forbidden",
  MONITOR_ARMED: "409 Conflict",
  IDENTITY_UNAVAILABLE: "503 Service Unavailable",
  HANDLER_ERROR: "500 Internal Server Error",
  RPC_ERROR: "500 Internal Server Error",
};

/** The whole HTTP response to a one-reply call: its result as JSON, or its error with that error's status. */
export function callAnswer(response: Extract<RpcLine, { kind: "reply" | "error" }>): string {
  const status = response.kind === "reply" ? "200 OK" : STATUS_BY_CODE[response.error.code];
  const body = JSON.stringify(response.kind === "reply" ? response.result : response.error) ?? "null";
  return `HTTP/1.1 ${status}\r\nContent-Type: ${CONTENT_TYPES.json}\r\nContent-Length: ${Buffer.byteLength(body)}\r\nConnection: close\r\n\r\n${body}`;
}

function refuse(socket: ExchangeSocket, status: string): Phase {
  socket.write(`HTTP/1.1 ${status}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n`);
  socket.end();
  return CLOSED;
}

function readStartLine(socket: ExchangeSocket, line: string): Phase {
  const start = START_LINE.exec(line);
  if (start === null) return { at: "lines" };
  const path = start[2] ?? "";
  const ends = END_BY_PATH.get(path);
  const methodPath = path.startsWith(`${HTTP_PATHS.rpc}/`) ? path.slice(`${HTTP_PATHS.rpc}/`.length) : undefined;
  if (ends === undefined && methodPath === undefined) return refuse(socket, "404 Not Found");
  if (start[1] !== "POST") return refuse(socket, "405 Method Not Allowed");
  if (methodPath !== undefined) {
    if (!isRpcMethod(methodPath)) return refuse(socket, "404 Not Found");
    return { at: "head", head: { ends: "called", method: methodPath, length: undefined, bearer: undefined } };
  }
  if (ends === undefined) return refuse(socket, "404 Not Found");
  return { at: "head", head: { ends, method: undefined, length: undefined, bearer: undefined } };
}

function withHeader(head: Head, line: string): Head {
  const colon = line.indexOf(":");
  const name = line.slice(0, colon).trim().toLowerCase();
  const text = line.slice(colon + 1).trim();
  if (name === "content-length") return { ...head, length: /^\d+$/.test(text) && Number.isSafeInteger(Number(text)) ? Number(text) : undefined };
  if (name === "authorization") return { ...head, bearer: text.replace(/^Bearer +/i, "") };
  return head;
}

function openExchange(socket: ExchangeSocket, head: Head, options: EnvelopeOptions): Phase {
  if (head.length === undefined) return refuse(socket, "411 Length Required");
  if (options.token !== null && head.bearer !== options.token) return refuse(socket, "401 Unauthorized");
  if (head.ends === "called") {
    if (head.method === undefined) return refuse(socket, "404 Not Found");
    const exchange: HttpExchange = { unread: head.length, owed: 0, ends: "called", method: head.method };
    options.onExchange(exchange);
    return { at: "body", exchange };
  }
  const exchange: HttpExchange = { unread: head.length, owed: 0, ends: head.ends };
  options.onExchange(exchange);
  return { at: "body", exchange };
}

/** Validate the complete body before sending a success header or dispatching a line. */
function readBody(socket: ExchangeSocket, exchange: HttpExchange, body: Buffer, options: EnvelopeOptions): Phase {
  const length = exchange.unread;
  if (exchange.ends === "called") {
    const text = body.subarray(0, length).toString("utf8");
    let params: unknown;
    if (text.trim() !== "") {
      try {
        params = JSON.parse(text);
      } catch {
        return refuse(socket, "400 Bad Request");
      }
    }
    exchange.unread = 0;
    exchange.owed = 1;
    if (isStreamMethod(exchange.method)) socket.write(ACCEPTED);
    options.onLine(JSON.stringify({ id: CALL_ID, method: exchange.method, ...(params === undefined ? {} : { params }) }));
    return CLOSED;
  }
  // A newline beyond the boundary cannot complete a line within this body.
  if (body.length > length && length > 0 && body[length - 1] !== LINE_FEED_BYTE) return refuse(socket, "400 Bad Request");
  const lines = body.subarray(0, length).toString("utf8").split("\n").filter((line) => line.trim() !== "");
  exchange.unread = 0;
  exchange.owed = lines.length;
  socket.write(ACCEPTED);
  for (const line of lines) options.onLine(line);
  if (exchange.ends === "answered" && exchangeAnswered(exchange)) socket.end();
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

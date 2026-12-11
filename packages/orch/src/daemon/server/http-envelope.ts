// The HTTP envelope of the daemon protocol: one POST whose body is request lines and whose response
// body is the answer lines. `/rpc` ends once every line is answered; `/next` ends at the first push.
import { Buffer } from "node:buffer";
import { CONTENT_TYPES, HTTP_PATHS } from "../../protocol/http.ts";

export interface ExchangeSocket {
  write(text: string): unknown;
  end(): unknown;
}

/** What ends a response: every line answered (`/rpc`), or the first delivery or monitor line pushed (`/next`). */
export type ExchangeEnd = "answered" | "delivered";

export interface HttpExchange {
  /** Body bytes not yet read. */
  unread: number;
  /** Request lines not yet answered. */
  owed: number;
  readonly ends: ExchangeEnd;
}

export interface EnvelopeOptions {
  /** The bearer token an exchange must carry, or null where the transport itself is private. */
  readonly token: string | null;
  readonly onExchange: (exchange: HttpExchange) => void;
  readonly onLine: (line: string) => void;
}

interface Head {
  readonly ends: ExchangeEnd;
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
const CLOSED: Phase = { at: "closed" };

export function exchangeAnswered(exchange: HttpExchange): boolean {
  return exchange.unread === 0 && exchange.owed === 0;
}

function refuse(socket: ExchangeSocket, status: string): Phase {
  socket.write(`HTTP/1.1 ${status}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n`);
  socket.end();
  return CLOSED;
}

function readStartLine(socket: ExchangeSocket, line: string): Phase {
  const start = START_LINE.exec(line);
  if (start === null) return { at: "lines" };
  const ends = END_BY_PATH.get(start[2] ?? "");
  if (ends === undefined) return refuse(socket, "404 Not Found");
  if (start[1] !== "POST") return refuse(socket, "405 Method Not Allowed");
  return { at: "head", head: { ends, length: undefined, bearer: undefined } };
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
  const exchange: HttpExchange = { unread: head.length, owed: 0, ends: head.ends };
  options.onExchange(exchange);
  return { at: "body", exchange };
}

/** Validate the complete body before sending a success header or dispatching a line. */
function readBody(socket: ExchangeSocket, exchange: HttpExchange, body: Buffer, options: EnvelopeOptions): Phase {
  const length = exchange.unread;
  // A newline beyond the boundary cannot complete a line within this body.
  if (body.length > length && length > 0 && body[length - 1] !== 10) return refuse(socket, "400 Bad Request");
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
      const newline = buffer.indexOf(10);
      if (newline < 0) return;
      const raw = buffer.subarray(0, newline).toString("utf8");
      buffer = buffer.subarray(newline + 1);
      phase = readLine(socket, phase, raw, options);
    }
  };
}

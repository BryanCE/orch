// The HTTP envelope of the daemon protocol: a POST whose body is request lines and whose response
// body is the answer lines. `/rpc` ends once every line is answered; `/next` ends at the first delivery.
import { Buffer } from "node:buffer";

/** The part of a connection an exchange writes to. */
export interface ExchangeSocket {
  write(text: string): unknown;
  end(): unknown;
}

export type ExchangeEnd = "answered" | "delivered";

/** One HTTP exchange on a connection. */
export interface HttpExchange {
  /** Body bytes not yet read. */
  unread: number;
  /** Request lines not yet answered. */
  owed: number;
  /** What ends the response: every line answered (`/rpc`), or the first delivery pushed (`/next`). */
  readonly ends: ExchangeEnd;
}

export interface EnvelopeOptions {
  /** The bearer token an exchange must carry, or null where the transport itself is private. */
  readonly token: string | null;
  /** Called once, before the first line of an exchange. */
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
const END_BY_PATH: ReadonlyMap<string, ExchangeEnd> = new Map([["/rpc", "answered"], ["/next", "delivered"]]);
const ACCEPTED = "HTTP/1.1 200 OK\r\nContent-Type: application/x-ndjson\r\nConnection: close\r\n\r\n";
const CLOSED: Phase = { at: "closed" };

/** Whether an exchange has read its whole body and answered every line of it. */
export function exchangeAnswered(exchange: HttpExchange): boolean {
  return exchange.unread <= 0 && exchange.owed === 0;
}

function exchangeSettled(exchange: HttpExchange): boolean {
  return exchange.ends === "answered" && exchangeAnswered(exchange);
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
  if (name === "content-length") return { ...head, length: /^\d+$/.test(text) ? Number(text) : undefined };
  if (name === "authorization") return { ...head, bearer: text.replace(/^Bearer +/i, "") };
  return head;
}

function openExchange(socket: ExchangeSocket, head: Head, options: EnvelopeOptions): Phase {
  if (head.length === undefined) return refuse(socket, "411 Length Required");
  if (options.token !== null && head.bearer !== options.token) return refuse(socket, "401 Unauthorized");
  socket.write(ACCEPTED);
  const exchange: HttpExchange = { unread: head.length, owed: 0, ends: head.ends };
  options.onExchange(exchange);
  if (exchangeSettled(exchange)) socket.end();
  return exchange.unread > 0 ? { at: "body", exchange } : CLOSED;
}

function readBodyLine(socket: ExchangeSocket, exchange: HttpExchange, raw: string, options: EnvelopeOptions): Phase {
  exchange.unread -= Buffer.byteLength(raw) + 1;
  if (raw.trim() !== "") {
    exchange.owed += 1;
    options.onLine(raw);
  }
  if (exchangeSettled(exchange)) socket.end();
  return exchange.unread > 0 ? { at: "body", exchange } : CLOSED;
}

/** Read a connection's lines as bare request lines, or as the one HTTP exchange that carries them. */
export function envelopeReader(socket: ExchangeSocket, options: EnvelopeOptions): (raw: string) => void {
  let phase: Phase = { at: "start" };
  return (raw) => {
    const line = raw.replace(/\r$/, "");
    if (phase.at === "head") {
      phase = line === "" ? openExchange(socket, phase.head, options) : { at: "head", head: withHeader(phase.head, line) };
      return;
    }
    if (phase.at === "body") {
      phase = readBodyLine(socket, phase.exchange, raw, options);
      return;
    }
    if (phase.at === "start") phase = readStartLine(socket, line);
    if (phase.at === "lines") options.onLine(raw);
  };
}

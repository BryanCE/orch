import type { OrchDir } from "../../types/core.ts";
import type { Socket } from "node:net";
import type { Readable } from "node:stream";
import type { EndpointPaths } from "../../types/daemon.ts";
import { liveDaemonRegistration } from "./process.ts";
import { daemonRuntimeFiles } from "./runtime-files.ts";
import { decodeLine, encodeLine } from "../../protocol/codec.ts";
import { SOCKET_FRAMING, type RpcLine } from "../../protocol/lines.ts";
import type { RpcErrorCode } from "../../protocol/enums.ts";
import type { Machine } from "../../machine.ts";

/** Nothing holds the endpoint: every dial was refused or found no endpoint at all. */
export class DaemonAbsentError extends Error {
  readonly code = "DAEMON_ABSENT";
  readonly lastEvent: string | null;
  constructor(orchDir: OrchDir, lastEvent: string | null = null) {
    super(`orchd daemon is absent (${orchDir})${lastEvent === null ? "" : `; orchd last logged ${lastEvent}`}`);
    this.name = "DaemonAbsentError";
    this.lastEvent = lastEvent;
  }
}

/** How far a request got before its budget ran out. At `response` orchd holds the request
 *  and may have acted on it; at `connect` it never saw it. */
export interface DaemonSilence { readonly stage: "connect" | "response"; readonly timeoutMs: number }

/** A dial or request outran its budget. Says nothing about liveness. */
export class DaemonUnreachableError extends Error {
  readonly code = "DAEMON_UNREACHABLE";
  readonly silence: DaemonSilence;
  constructor(silence: DaemonSilence) {
    super(`orchd did not answer within ${silence.timeoutMs}ms (${silence.stage}); its liveness is unknown`);
    this.name = "DaemonUnreachableError";
    this.silence = silence;
  }
}

export class RpcError extends Error {
  readonly code: RpcErrorCode;
  constructor(code: RpcErrorCode, message: string) {
    super(message);
    this.name = "RpcError";
    this.code = code;
  }
}

export function endpointPaths(orchDir: OrchDir, getenv: Machine["getenv"]): EndpointPaths {
  const registration = liveDaemonRegistration(getenv, orchDir);
  if (registration) return { socket: registration.socket, port: registration.port, token: registration.token };
  const files = daemonRuntimeFiles(orchDir);
  return { socket: files.socket, port: files.port, token: files.token };
}

/** Write one already-encoded line to a live socket. */
export function writeEncodedLine(socket: Socket, encoded: string, written?: () => void): void {
  if (!socket.destroyed) socket.write(encoded, written);
}

/** Write one line; `written` runs once the socket has taken it. */
export function lineResponse(socket: Socket, line: RpcLine, written?: () => void): void {
  writeEncodedLine(socket, encodeLine(line), written);
}

export function responseError(line: Extract<RpcLine, { kind: "error" }>): RpcError {
  return new RpcError(line.error.code, line.error.message);
}

/** Call `onLine` with each newline-terminated line a stream carries. */
export function framedLineReader(stream: Readable, onLine: (line: string) => void): void {
  let buffer = "";
  stream.setEncoding(SOCKET_FRAMING.encoding);
  stream.on("data", (chunk: string) => {
    buffer += chunk;
    let newline = buffer.indexOf(SOCKET_FRAMING.delimiter);
    while (newline >= 0) {
      const line = buffer.slice(0, newline);
      buffer = buffer.slice(newline + SOCKET_FRAMING.delimiter.length);
      onLine(line);
      newline = buffer.indexOf(SOCKET_FRAMING.delimiter);
    }
  });
}

export function readRpcLines(stream: Readable, onLine: (line: RpcLine) => void): void {
  framedLineReader(stream, (raw) => {
    const line = decodeLine(raw);
    if (line !== null) onLine(line);
  });
}

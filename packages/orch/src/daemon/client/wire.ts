import type { OrchDir } from "../../types/core.ts";
import type { Socket } from "node:net";
import type { Readable } from "node:stream";
import type { EndpointPaths } from "../../types/daemon.ts";
import { liveDaemonRegistration } from "./process.ts";
import { daemonRuntimeFiles } from "./runtime-files.ts";
import { encodeLine, type RpcLine } from "../../protocol/codec.ts";
import { parseRpcLine } from "../../protocol/codec.ts";
import type { RpcErrorCode } from "../../protocol/lines.ts";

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

/** A dial or request outran its budget. Says nothing about liveness. */
export class DaemonUnreachableError extends Error {
  readonly code = "DAEMON_UNREACHABLE";
  constructor(stage: "connect" | "response") {
    super(`orchd did not answer in time (${stage}); its liveness is unknown`);
    this.name = "DaemonUnreachableError";
  }
}

export class RpcError extends Error {
  readonly code: RpcErrorCode;
  readonly data: unknown;
  constructor(code: RpcErrorCode, message: string, data?: unknown) {
    super(message);
    this.name = "RpcError";
    this.code = code;
    this.data = data;
  }
}

export function endpointPaths(orchDir: OrchDir): EndpointPaths {
  const registration = liveDaemonRegistration(orchDir);
  if (registration) return { socket: registration.socket, port: registration.port, token: registration.token };
  const files = daemonRuntimeFiles(orchDir);
  return { socket: files.socket, port: files.port, token: files.token };
}

/** Write one already-encoded line to a live socket. */
export function writeEncodedLine(socket: Socket, encoded: string): void {
  if (!socket.destroyed) socket.write(encoded);
}

export function lineResponse(socket: Socket, line: RpcLine): void {
  writeEncodedLine(socket, encodeLine(line));
}

export function responseError(line: Extract<RpcLine, { kind: "error" }>): RpcError {
  return new RpcError(line.error.code, line.error.message, line.error.data);
}

/** Call `onLine` with each newline-terminated line a stream carries. */
export function framedLineReader(stream: Readable, onLine: (line: string) => void): void {
  let buffer = "";
  stream.setEncoding("utf8");
  stream.on("data", (chunk: string) => {
    buffer += chunk;
    let newline = buffer.indexOf("\n");
    while (newline >= 0) {
      const line = buffer.slice(0, newline);
      buffer = buffer.slice(newline + 1);
      onLine(line);
      newline = buffer.indexOf("\n");
    }
  });
}

export function readJsonMessages(socket: Socket, onMessage: (line: RpcLine) => void): void {
  framedLineReader(socket, (raw) => {
    const line = raw.trim();
    if (!line) return;
    try {
      const parsed: unknown = JSON.parse(line);
      const message = parseRpcLine(parsed);
      if (message !== null) onMessage(message);
    } catch {
      // Ignore malformed unsolicited data from the server.
    }
  });
}

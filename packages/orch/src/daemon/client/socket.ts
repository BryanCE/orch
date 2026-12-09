// One-shot socket transport shared by every orchd and plexer dial site. Node
// built-ins + util.ts only, so shim bundles can pull it. Method vocabulary stays typed
// at the protocol boundary; this module owns the socket transport.
import { createConnection } from "node:net";
import { existsSync } from "node:fs";
import { daemonRuntimeFiles, readPortPath } from "./runtime-files.ts";
import { sleep } from "../../util.ts";
import type { OrchDir } from "../../types/core.ts";
import { daemonResult, type ParamsOf, type ResultOf, type RpcMethod } from "./protocol.ts";
import { encodeRequest, parseRpcLine, type RpcLine } from "../../protocol/codec.ts";
import { framedLineReader } from "./wire.ts";

export function readPortFile(orchDir: OrchDir): number | undefined {
  return readPortPath(daemonRuntimeFiles(orchDir).port);
}

/** Where orchd listens: its unix socket when the file exists, then its TCP port when one is advertised. */
export function daemonEndpoints(orchDir: OrchDir): (string | number)[] {
  const socket = daemonRuntimeFiles(orchDir).socket;
  const endpoints: (string | number)[] = existsSync(socket) ? [socket] : [];
  const port = readPortFile(orchDir);
  if (port !== undefined) endpoints.push(port);
  return endpoints;
}

export type ReportMethod = "report-status" | "report-result" | "report-prompt" | "report-harness-event" | "question";

/** Send one report until orchd accepts it or the wait runs out. A session can start
 *  before the spawn that launched it has registered the agent. */
export async function reportUntilAccepted<M extends ReportMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timing: { readonly timeoutMs: number; readonly waitMs: number; readonly pollMs: number },
): Promise<boolean> {
  const deadline = Date.now() + timing.waitMs;
  while (!await reportOnce(orchDir, method, params, timing.timeoutMs)) {
    if (Date.now() >= deadline) return false;
    await sleep(timing.pollMs);
  }
  return true;
}

/** Send one report to the daemon, trying its unix socket before its TCP port. */
export async function reportOnce<M extends ReportMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number,
): Promise<boolean> {
  return await requestOnce(orchDir, method, params, timeoutMs) !== undefined;
}

/** Send one request to the daemon: its typed result, or undefined when it refused or did not reply. */
export async function requestOnce<M extends RpcMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number,
): Promise<ResultOf<M> | undefined> {
  const encoded = encodeRequest(1, method, params);
  for (const endpoint of daemonEndpoints(orchDir)) {
    const raw = await requestEncodedLine(endpoint, encoded, timeoutMs);
    if (raw === undefined) continue;
    let value: unknown;
    try {
      value = JSON.parse(raw);
    } catch {
      return undefined;
    }
    const line = parseRpcLine(value);
    if (line?.kind === "reply") return daemonResult(method, line.result);
    return undefined;
  }
  return undefined;
}

export interface JsonLineLink {
  /** Write one typed daemon request. False when the socket is gone. */
  request<M extends RpcMethod>(id: number, method: M, params: ParamsOf<M>): boolean;
  close(): void;
}

/** Open a newline-framed connection that remains open until either side closes it. */
export function openJsonLineLink(
  endpoint: string | number,
  handlers: { onLine(line: RpcLine): void; onClose(): void },
): Promise<JsonLineLink | undefined> {
  return new Promise((resolve) => {
    const socket = typeof endpoint === "string"
      ? createConnection(endpoint)
      : createConnection({ host: "127.0.0.1", port: endpoint });
    let connected = false;
    let settled = false;
    let closed = false;

    socket.unref();
    socket.setEncoding("utf8");

    const closeOnce = (): void => {
      if (closed) return;
      closed = true;
      socket.destroy();
      if (connected) handlers.onClose();
    };

    const link: JsonLineLink = {
      request<M extends RpcMethod>(id: number, method: M, params: ParamsOf<M>): boolean {
        if (!connected || closed || socket.destroyed) return false;
        try {
          socket.write(encodeRequest(id, method, params));
          return true;
        } catch {
          closeOnce();
          return false;
        }
      },
      close: closeOnce,
    };

    socket.on("connect", () => {
      if (settled || closed) return;
      connected = true;
      settled = true;
      resolve(link);
    });
    framedLineReader(socket, (raw) => {
      const line = raw.replace(/\r$/, "");
      if (!line) return;
      try {
        const parsed = parseRpcLine(JSON.parse(line));
        if (parsed !== null) handlers.onLine(parsed);
      } catch {
        // Ignore malformed unsolicited data from the daemon.
      }
    });
    socket.on("error", () => {
      if (!connected) {
        if (!settled) {
          settled = true;
          socket.destroy();
          resolve(undefined);
        }
        return;
      }
      closeOnce();
    });
    socket.on("end", () => {
      if (!connected && !settled) {
        settled = true;
        socket.destroy();
        resolve(undefined);
        return;
      }
      closeOnce();
    });
  });
}

/**
 * Connect once to a unix socket path or a `127.0.0.1` TCP port, write `payload`
 * as a single JSON line, and resolve the first response line (trailing newline
 * stripped). Resolves undefined on connect/socket error, on `end` before a full
 * line, or when `timeoutMs` elapses.
 */
export function requestJsonLine(endpoint: string | number, payload: unknown, timeoutMs: number): Promise<string | undefined> {
  return requestEncodedLine(endpoint, `${JSON.stringify(payload)}\n`, timeoutMs);
}

function requestEncodedLine(endpoint: string | number, encoded: string, timeoutMs: number): Promise<string | undefined> {
  return new Promise((resolve) => {
    const socket = typeof endpoint === "string"
      ? createConnection(endpoint)
      : createConnection({ host: "127.0.0.1", port: endpoint });
    let settled = false;
    const finish = (line: string | undefined): void => {
      if (settled) return;
      settled = true;
      clearTimeout(timeout);
      socket.destroy();
      resolve(line);
    };
    const timeout = setTimeout(() => finish(undefined), timeoutMs);
    timeout.unref?.();
    socket.setEncoding("utf8");
    socket.on("error", () => finish(undefined));
    socket.on("end", () => finish(undefined));
    socket.on("connect", () => socket.write(encoded));
    framedLineReader(socket, (line) => finish(line.replace(/\r$/, "")));
  });
}

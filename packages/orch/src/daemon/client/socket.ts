// One-shot socket transport shared by every orchd and plexer dial site. Node
// built-ins + util.ts only, so shim bundles can pull it. Method vocabulary stays typed
// at the protocol boundary; this module owns the socket transport.
import { createConnection, type Socket } from "node:net";
import { existsSync } from "node:fs";
import { daemonRuntimeFiles, readPortPath } from "./runtime-files.ts";
import { sleep } from "../../util.ts";
import type { OrchDir } from "../../types/core.ts";
import { daemonResult, type ParamsOf, type ResultOf, type RpcMethod } from "../../protocol/methods.ts";
import { LOOPBACK_HOST } from "../../protocol/discovery.ts";
import { decodeLine, encodeRequest } from "../../protocol/codec.ts";
import { SOCKET_FRAMING, type RpcLine } from "../../protocol/lines.ts";
import type { CallerCredential } from "../../protocol/shapes/caller.ts";
import { framedLineReader, readRpcLines } from "./wire.ts";

/** Open a connection to a unix socket path or a loopback TCP port. */
export function openConnection(endpoint: string | number): Socket {
  return typeof endpoint === "string" ? createConnection(endpoint) : createConnection({ host: LOOPBACK_HOST, port: endpoint });
}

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

/** Who sends a report, and the agent key it is reported under. */
export interface Reporter {
  readonly key: string;
  readonly caller: CallerCredential;
}

/** Send one report until orchd accepts it or the wait runs out. A session can start before the spawn
 *  that launched it has registered the agent, so the report first waits for the agent's row. */
export async function reportUntilAccepted<M extends ReportMethod>(
  orchDir: OrchDir,
  reporter: Reporter,
  method: M,
  params: ParamsOf<M>,
  timing: { readonly timeoutMs: number; readonly waitMs: number; readonly pollMs: number },
): Promise<boolean> {
  const deadline = performance.now() + timing.waitMs;
  const registered = await untilReached(
    () => requestOutcome(orchDir, "agent-wait", { caller: reporter.caller, target: reporter.key, until: { kind: "registered" }, timeoutMs: timing.waitMs }, timing.waitMs + timing.timeoutMs),
    orchdAnswered,
    deadline,
    timing.pollMs,
  );
  if (registered.kind !== "result" || !registered.result.reached) return false;
  const reported = await untilReached(() => requestOutcome(orchDir, method, params, timing.timeoutMs), orchdAnswered, deadline, timing.pollMs);
  return reported.kind === "result";
}

/** Send one report to the daemon, trying its unix socket before its TCP port. */
export async function reportOnce<M extends ReportMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number,
): Promise<boolean> {
  return (await requestOutcome(orchDir, method, params, timeoutMs)).kind === "result";
}

/** Send one request to the daemon: its typed result, or undefined when it refused or did not reply. */
export async function requestOnce<M extends RpcMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number,
): Promise<ResultOf<M> | undefined> {
  const outcome = await requestOutcome(orchDir, method, params, timeoutMs);
  return outcome.kind === "result" ? outcome.result : undefined;
}

/** What orchd answered to one request: its typed result, a refusal it answered with an error line, or
 *  `unreachable` when no endpoint answered. */
export type RequestOutcome<M extends RpcMethod> = Answered<M> | { readonly kind: "unreachable" };

/** A request orchd answered: its result, or the error line it refused with. */
type Answered<M extends RpcMethod> = { readonly kind: "result"; readonly result: ResultOf<M> } | { readonly kind: "refused" };

/** Send one request to the daemon, trying its unix socket before its TCP port, and say how it ended. */
export async function requestOutcome<M extends RpcMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number,
): Promise<RequestOutcome<M>> {
  const encoded = encodeRequest(1, method, params);
  for (const endpoint of daemonEndpoints(orchDir)) {
    const raw = await requestEncodedLine(endpoint, encoded, timeoutMs);
    if (raw === undefined) continue;
    const line = decodeLine(raw);
    if (line?.kind === "reply") return { kind: "result", result: daemonResult(method, line.result) };
    return { kind: "refused" };
  }
  return { kind: "unreachable" };
}

/** A request orchd answered, with or without a result. Only an unreachable endpoint is not an answer. */
function orchdAnswered<M extends RpcMethod>(outcome: RequestOutcome<M>): boolean {
  return outcome.kind !== "unreachable";
}

/** Send one attempt at a time until `reached` takes an outcome or `deadline` passes, and return the last outcome.
 *  Attempts are `pollMs` apart: nothing that answers can wake an attempt that found no one, so it is tried again. */
export async function untilReached<T>(send: () => Promise<T>, reached: (outcome: T) => boolean, deadline: number, pollMs: number): Promise<T> {
  for (;;) {
    const outcome = await send();
    if (reached(outcome) || performance.now() >= deadline) return outcome;
    await sleep(pollMs);
  }
}

/** Send one request to orchd until it answers with a result `accept` takes, or `deadline` passes. A refusal is an
 *  answer and ends the wait without a result. Returns the accepted result, or undefined. */
export async function requestUntilAnswered<M extends RpcMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  wait: { readonly deadline: number; readonly timeoutMs: number; readonly pollMs: number },
  accept: (result: ResultOf<M>) => boolean,
): Promise<ResultOf<M> | undefined> {
  const outcome = await untilReached(
    () => requestOutcome(orchDir, method, params, wait.timeoutMs),
    (outcome) => outcome.kind === "refused" || (outcome.kind === "result" && accept(outcome.result)),
    wait.deadline,
    wait.pollMs,
  );
  return outcome.kind === "result" && accept(outcome.result) ? outcome.result : undefined;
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
    const socket = openConnection(endpoint);
    let connected = false;
    let settled = false;
    let closed = false;

    socket.unref();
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
    readRpcLines(socket, (line) => handlers.onLine(line));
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
 * Connect once to a unix socket path or a loopback TCP port, write `payload`
 * as a single JSON line, and resolve the first response line (trailing newline
 * stripped). Resolves undefined on connect/socket error, on `end` before a full
 * line, or when `timeoutMs` elapses.
 */
export function requestJsonLine(endpoint: string | number, payload: unknown, timeoutMs: number): Promise<string | undefined> {
  return requestEncodedLine(endpoint, `${JSON.stringify(payload)}${SOCKET_FRAMING.delimiter}`, timeoutMs);
}

function requestEncodedLine(endpoint: string | number, encoded: string, timeoutMs: number): Promise<string | undefined> {
  return new Promise((resolve) => {
    const socket = openConnection(endpoint);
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
    socket.setEncoding(SOCKET_FRAMING.encoding);
    socket.on("error", () => finish(undefined));
    socket.on("end", () => finish(undefined));
    socket.on("connect", () => socket.write(encoded));
    framedLineReader(socket, (line) => finish(line.replace(/\r$/, "")));
  });
}

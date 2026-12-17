import type { Logger, OrchDir } from "../../types/core.ts";
import type { CallerCredential } from "../../protocol/shapes/caller.ts";
import type { Socket } from "node:net";
import { existsSync } from "node:fs";
import { readPortPath } from "./runtime-files.ts";
import type { EventSubscription } from "../../types/daemon.ts";
import type { EventLogPlace } from "../../protocol/event-log-place.ts";
import { daemonResult, type ParamsOf, type ResultOf, type RpcMethod } from "../../protocol/methods.ts";
import type { StreamVerb } from "../../protocol/enums.ts";
import { DaemonAbsentError, DaemonUnreachableError, endpointPaths, readRpcLines, responseError } from "./wire.ts";
import { encodeRequest } from "../../protocol/codec.ts";
import type { RpcLine } from "../../protocol/lines.ts";
import { errorMessage, isRecord } from "../../util.ts";
import { SETTINGS_DEFAULTS } from "../../settings/schema.ts";
import { openConnection } from "./socket.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import type { Machine } from "../../machine.ts";

/** Request ids correlate a reply to its request on ONE socket; each connection starts its own count. */
function requestIds(): () => number {
  let next = 1;
  return () => next++;
}

/**
 * Issue the caller's identity. One mechanism serves both transports: the token file
 * is `0600` in a directory only this uid can read, so presenting it proves the caller
 * is the same uid as the daemon — exactly what peer credentials establish, and the
 * only proof portable node can obtain (it exposes neither SO_PEERCRED nor a peer's
 * ancestry, and scraping `/proc` or `ss` for them works on Linux alone).
 *
 * The session pid and label are the caller's own report, used for continuity and
 * display, never for authorization: a same-uid caller that misreports its session
 * gains nothing it could not already do by dialing again.
 */
function connect(pathOrPort: string | number, timeoutMs: number): Promise<Socket> {
  return new Promise((resolve, reject) => {
    const socket = openConnection(pathOrPort);
    let settled = false;
    // The timeout rejects WITHOUT destroying: tearing down a socket whose
    // native connect is still in flight makes the late completion surface as
    // an uncatchable error on Windows. The connect/error handlers stay armed
    // and destroy the socket once the native attempt actually settles.
    const timer = setTimeout(() => {
      if (settled) return;
      settled = true;
      socket.unref();
      reject(new DaemonUnreachableError({ stage: "connect", timeoutMs }));
    }, timeoutMs);
    socket.once("connect", () => {
      clearTimeout(timer);
      if (settled) {
        socket.destroy();
        return;
      }
      settled = true;
      resolve(socket);
    });
    // "on", not "once": a Windows pipe connect can emit a second error after the
    // first settles the promise — an unlistened emission throws in the caller.
    socket.on("error", (error: Error) => {
      clearTimeout(timer);
      socket.destroy();
      if (settled) return;
      settled = true;
      reject(error);
    });
  });
}

/** Why a dial yielded no socket. Only these two codes prove nothing is listening;
 *  every other failure (a full accept backlog's EAGAIN, EACCES, a timeout) leaves
 *  liveness unknown, and callers must not act as if the daemon were dead. */
const NOT_LISTENING_CODES = new Set(["ENOENT", "ECONNREFUSED"]);

type DialSilence = "not-listening" | "unreachable";

function silenceOf(error: unknown): DialSilence {
  const code = isRecord(error) && typeof error.code === "string" ? error.code : undefined;
  return code !== undefined && NOT_LISTENING_CODES.has(code) ? "not-listening" : "unreachable";
}

/** Dial one daemon endpoint, or say why it stayed silent. An absent unix-socket
 *  path is skipped without dialing — a dead pipe path faults uncatchably on
 *  Windows, and a missing endpoint is proof nothing listens there. */
async function dialEndpoint(endpoint: string | number | undefined, timeoutMs: number): Promise<Socket | DialSilence> {
  if (endpoint === undefined) return "not-listening";
  if (typeof endpoint === "string" && !existsSync(endpoint)) return "not-listening";
  try {
    return await connect(endpoint, timeoutMs);
  } catch (error: unknown) {
    return silenceOf(error);
  }
}

function stayedSilent(outcome: Socket | DialSilence): outcome is DialSilence {
  return typeof outcome === "string";
}

/** Dial orchd. Deliberately NOT retried: callers probe with a short budget to tell a
 *  daemon that is not listening from a live one, and reattempts would turn that verdict
 *  into a multi-second stall. A slow orchd is handled by giving the CALL a budget that
 *  matches its work. Absent only when BOTH endpoints proved nothing is listening —
 *  otherwise the daemon is merely unreachable and may be perfectly healthy. */
export async function connectDaemon(orchDir: OrchDir, timeoutMs: number, getenv: Machine["getenv"]): Promise<Socket> {
  const paths = endpointPaths(orchDir, getenv);
  const unix = await dialEndpoint(paths.socket, timeoutMs);
  if (!stayedSilent(unix)) return unix;
  const loopback = await dialEndpoint(readPortPath(paths.port), timeoutMs);
  if (!stayedSilent(loopback)) return loopback;
  if (unix === "not-listening" && loopback === "not-listening") throw new DaemonAbsentError(orchDir);
  throw new DaemonUnreachableError({ stage: "connect", timeoutMs });
}



function receiveResponse(socket: Socket, id: number, timeoutMs: number): Promise<Extract<RpcLine, { kind: "reply" | "error" }>> {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => {
      socket.destroy();
      reject(new DaemonUnreachableError({ stage: "response", timeoutMs }));
    }, timeoutMs);
    readRpcLines(socket, (line) => {
      if ((line.kind === "reply" || line.kind === "error") && line.id === id) {
        clearTimeout(timer);
        resolve(line);
      }
    });
    socket.once("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
    socket.once("close", () => {
      clearTimeout(timer);
      reject(new Error("RPC connection closed"));
    });
  });
}
/** Make one request, probing the unix socket before the loopback-TCP port file. */
export async function rpcCall<M extends RpcMethod>(
  orchDir: OrchDir,
  method: M,
  params: ParamsOf<M>,
  timeoutMs: number, getenv: Machine["getenv"],
): Promise<ResultOf<M>> {
  const socket = await connectDaemon(orchDir, timeoutMs, getenv);
  const nextId = requestIds();
  const id = nextId();
  try {
    socket.write(encodeRequest(id, method, params));
    const response = await receiveResponse(socket, id, timeoutMs);
    if (response.kind === "error") throw responseError(response);
    return daemonResult(method, response.result);
  } finally {
    socket.destroy();
  }
}

/**
 * Subscribe to daemon-pushed events, self-healing across daemon restarts. The
 * socket dying is the disconnect signal: on close or error the subscription
 * redials with bounded exponential backoff — reading `orchd.port` fresh each
 * attempt via {@link connectDaemon}, since the port changes when the daemon
 * comes back on a new instance — and resubscribes on success. It retries
 * forever at the capped interval; only {@link EventSubscription.close} stops the
 * loop, and every timer is `unref`'d so a pending retry never keeps the process
 * alive.
 */
export function subscribeEvents(
  orchDir: OrchDir,
  opts: { place?: EventLogPlace; logger?: Logger; stream?: number; verb?: StreamVerb; caller?: CallerCredential; timeoutMs: number; reconnectBaseMs?: number; reconnectCapMs?: number },
  onEvent: (event: NotifyEvent, seq: number) => void,
  getenv: Machine["getenv"], onRefused?: (message: string) => void,
): EventSubscription {
  let place = opts.place;
  let last = opts.place?.seq ?? 0;
  let socket: Socket | undefined;
  let closed = false;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  const reconnectBaseMs = opts.reconnectBaseMs ?? SETTINGS_DEFAULTS.daemon.reconnect_base_ms;
  const reconnectCapMs = opts.reconnectCapMs ?? SETTINGS_DEFAULTS.daemon.reconnect_cap_ms;
  let backoffMs = reconnectBaseMs;
  let retryAttempt = 0;

  const scheduleReconnect = (): void => {
    if (closed || retryTimer) return;
    const delay = backoffMs;
    retryAttempt += 1;
    opts.logger?.debug("retry.attempt", { attempt: retryAttempt, delay });
    backoffMs = Math.min(backoffMs * 2, reconnectCapMs);
    retryTimer = setTimeout(() => {
      retryTimer = undefined;
      connect();
    }, delay);
    retryTimer.unref?.();
  };

  // A dead socket means the daemon is gone; both error and close route here, but
  // only the first schedules — scheduleReconnect no-ops while a retry is pending.
  const onDisconnect = (): void => {
    socket = undefined;
    scheduleReconnect();
  };

  const connect = (): void => {
    if (closed) return;
    void connectDaemon(orchDir, opts.timeoutMs, getenv)
      .then((connected) => {
        if (closed) {
          connected.destroy();
          return;
        }
        socket = connected;
        const nextId = requestIds();
        let activeId = 0;
        let needsSnapshotResume = false;
        const sendSubscription = (): void => {
          activeId = nextId();
          connected.write(encodeRequest(activeId, "subscribe-events", {
            ...(place === undefined ? {} : { place }),
            ...(opts.stream === undefined ? {} : { stream: opts.stream }),
            ...(opts.verb === undefined ? {} : { verb: opts.verb }),
            ...(opts.caller === undefined ? {} : { caller: opts.caller }),
          }));
        };
        backoffMs = reconnectBaseMs; // a healthy dial resets the climb
        retryAttempt = 0;
        readRpcLines(connected, (line) => {
          switch (line.kind) {
            case "event":
              if (line.seq !== undefined) {
                // Events arrive in order, so the newest is the cursor, even when the log's
                // numbering started over under a replaced store.
                last = line.seq;
                if (place !== undefined) place = { ...place, seq: line.seq };
                try {
                  onEvent(line.event, line.seq);
                } catch (error: unknown) {
                  opts.logger?.warn("events.handler-failed", { error: errorMessage(error) });
                }
              }
              break;
            case "error":
              // A refused subscription ends here: redialing would be refused again.
              closed = true;
              connected.destroy();
              onRefused?.(line.error.message);
              break;
            case "reply":
              if (line.id === activeId) {
                const result = daemonResult("subscribe-events", line.result);
                place = result.place;
                last = result.place.seq;
                if (needsSnapshotResume) {
                  needsSnapshotResume = false;
                  sendSubscription();
                }
              }
              break;
            // The supplied place no longer continues; retry from the current place returned by the answer.
            case "snapshot-required":
              needsSnapshotResume = true;
              break;
          }
        });
        connected.once("error", onDisconnect);
        connected.once("close", onDisconnect);
        sendSubscription();
      })
      .catch(() => {
        // Daemon absent or the dial failed; keep retrying — it may return.
        scheduleReconnect();
      });
  };

  connect();

  return {
    close: () => {
      closed = true;
      if (retryTimer) {
        clearTimeout(retryTimer);
        retryTimer = undefined;
      }
      socket?.destroy();
      socket = undefined;
    },
    lastSeq: () => last,
  };
}
